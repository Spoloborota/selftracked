// Package prop_test is the design's `prop` vehicle for the umbrella rows of
// docs/v0-test-design.md §11: TC-SW-20, the rapid state machine over the
// table-backed entities, and TC-SW-21, its failure-replay contract.
//
// # What TC-SW-20 asserts
//
// A random sequence of verb invocations is drawn over epics, stories,
// tasks, criteria and links. Preconditions come from the transition
// matrices transcribed in package prop (schema `tasks_transition`,
// `stories_transition`, `epics_transition`) plus the verb-level guards the
// specification states around them — the WIP slot, §6.4's six close
// conditions, `epic dissolve`'s blockers, the terminal-epic guard, the
// duplicate-pairing rules. Most drawn actions are therefore LEGAL; one step
// in six is drawn from a matrix-illegal or guard-illegal set instead, and
// such a step must REFUSE with no state change at all.
//
// After every action three things are checked:
//
//   - `verify --fast` reports no red finding. This is the §7 partition that
//     needs neither serialization nor git — R4, DBOnly's R6–R9/R12, R10,
//     R15 and the Stage-0 container checks.
//   - Every status the database holds is in its declared domain, and every
//     status that CHANGED moved along an edge its matrix admits. This is
//     the row's "no matrix-illegal state is reachable" half, and it is
//     computed from two database snapshots rather than from the model, so a
//     model bug cannot hide a matrix violation.
//   - The database agrees with the model, entity by entity.
//
// At the END of every scenario the FULL `verify` must exit 0 — the
// serialization rule R1 (including the dump's round trip through the real
// §8.5 loader), the filesystem rules R2/R3 and the git rule R5.
//
// # Why the full verify is not run after every action
//
// The design row's words are "after every action `verify` (full) exits 0".
// The cadence here is `--fast` per action and full per scenario, and the
// difference is measured, not assumed: a full run rebuilds the whole
// database from the tracked dump (R1 check 2) and shells out to git (R5),
// which costs ~30x a fast one. Running it per action turns a 25-scenario
// suite into minutes and buys nothing the end-of-scenario run does not
// already prove, because the full-only rules are functions of the FINAL
// state — R1 compares the tracked dump with the live database, and the
// write pipeline regenerates that dump after every single action, so a
// mid-sequence R1 break survives to the end of the scenario. The two rules
// that are NOT purely final-state (R5's commit resolution, R3's file
// existence) are driven by actions whose own arguments the generator
// controls. The measured numbers are in the report; the design row's
// vehicle wording is unchanged, and this comment is the record of the
// cadence choice.
//
// # TC-SW-21 — replay
//
// rapid persists a failing case to `testdata/rapid/<test name>/*.fail` and
// replays every such file at the start of the next run before generating
// anything new. TestFailureReplayTCSW21 drives that machinery end to end
// against a deliberately failing property inside a scratch directory, so
// the contract is asserted rather than described. To replay a REAL
// TC-SW-20 failure by hand:
//
//	go test ./test/prop -run TestStateMachineTCSW20            # replays any *.fail found
//	go test ./test/prop -run TestStateMachineTCSW20 \
//	    -rapid.failfile=testdata/rapid/<dir>/<file>.fail       # replays exactly one
//
// # Step counts
//
// rapid's own defaults are 100 checks of ~30 actions. This suite lowers
// them so `go test ./...` stays fast, and raises them again under the
// `slow` build tag; see counts_default_test.go / counts_slow_test.go. Both are DEFAULTS: a
// `-rapid.checks` / `-rapid.steps` on the command line still wins, because
// TestMain sets them before testing's own flag.Parse runs.
package prop_test

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/migrate"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/verify"
	"github.com/Spoloborota/selftracked/test/prop"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// TestMain installs this suite's rapid defaults. They are written into the
// flag values BEFORE testing calls flag.Parse, so a command-line
// -rapid.checks / -rapid.steps overrides them and the file's numbers are a
// default rather than a ceiling.
func TestMain(m *testing.M) {
	for name, value := range map[string]int{"rapid.checks": propChecks, "rapid.steps": propSteps} {
		if f := flag.Lookup(name); f != nil {
			if err := f.Value.Set(strconv.Itoa(value)); err != nil {
				fmt.Fprintf(os.Stderr, "prop: cannot set %s: %v\n", name, err)
				os.Exit(1)
			}
		}
	}
	os.Exit(m.Run())
}

// instanceDir is the tracker directory every verb resolves relatively.
const instanceDir = ".selftracked"

// dirMode / fileMode match the repository's scratch-fixture convention.
const (
	dirMode  = 0o750
	fileMode = 0o600
)

// illegalOdds is the reciprocal probability of drawing a REFUSAL step: one
// step in illegalOdds is drawn from the illegal set. Legal steps have to
// dominate or the sequence never gets deep enough to reach a close.
const illegalOdds = 6

// homedOdds is the reciprocal probability that a generated task is homed
// to an epic; see doTaskCreate for why it is not one in two.
const homedOdds = 5

// redProofEnv is this suite's own red fixture, and it is a permanent part
// of the test rather than an edit somebody makes by hand.
//
// A property suite that has never been observed FAILING proves nothing
// when it passes: the generator could be drawing nothing, the invariant
// could be asserting nothing, and the run would look identical. Setting
// this variable disables the precondition filter for the refusal steps —
// every drawn ILLEGAL action is then classified as legal and required to
// exit 0 — so the suite must fail, and must shrink the failure to a
// minimal action sequence. Run it as:
//
//	SELFTRACKED_PROP_REDPROOF=1 go test ./test/prop -run TestStateMachineTCSW20
//
// Nothing in `make gates` sets it, and a gate run that did would fail
// loudly rather than silently weaken anything.
//
// The failing run leaves an artifact: rapid persists the shrunk case under
// test/prop/testdata/rapid/ and REPLAYS it on the next run, which is
// TC-SW-21's contract — so the file has to keep existing and no test may
// delete it. That path is GITIGNORED rather than tracked: the artifact is
// a local record of one machine's failing draw, not a fixture the
// repository ships, and the working tree stays clean after a red proof.
// Removing it by hand is safe; the next red proof writes it again.
const redProofEnv = "SELFTRACKED_PROP_REDPROOF"

// world is one generated scenario: a tracker in its own directory, the
// registry the CLI dispatches against, and the model the database is
// checked against.
type world struct {
	t   *rapid.T
	dir string
	reg *cli.Registry
	m   *prop.Model
	// head is the scratch repository's only commit. It is the one revision
	// a generated `--commits` cell can cite and have R5 resolve.
	head string
	// prev is the status snapshot taken before the last action, against
	// which the matrix check runs.
	prev snapshot
	// log is the argv of every action so far, printed on a failure so the
	// shrunk sequence is readable without re-deriving it from rapid's draws.
	log []string
}

// result is one invocation's outcome.
type result struct {
	code   int
	stdout string
	stderr string
}

// run dispatches one invocation in process, exactly as cmd/strk
// does. The working directory is the scenario's, set by newWorld.
func (w *world) run(argv ...string) result {
	var out, errb strings.Builder
	e := &cli.Env{Stdout: &out, Stderr: &errb}
	code := cli.Run(w.reg, e, argv)

	return result{code: code, stdout: out.String(), stderr: errb.String()}
}

// fatalf reports a failure with the whole action sequence attached: rapid
// shrinks the sequence, and the shrunk sequence is the artefact a reader
// needs, not the draw indices that produced it.
func (w *world) fatalf(format string, args ...any) {
	w.t.Helper()
	w.t.Fatalf("%s\naction sequence (%d):\n  %s",
		fmt.Sprintf(format, args...), len(w.log), strings.Join(w.log, "\n  "))
}

// snapshot is the status of every table-backed entity at one moment, read
// straight out of SQLite. Two snapshots make the matrix check.
type snapshot struct {
	epics   map[string]string
	stories map[string]string // "<slug>/<sid>" → status
	tasks   map[int]string
}

// snapshot reads every entity's status. It opens its own read-only handle
// per call: the verbs open and close their own, and a handle held across a
// write would be testing a connection lifetime nobody ships.
func (w *world) snapshot() snapshot {
	w.t.Helper()

	db, err := schema.OpenRead(filepath.Join(instanceDir, "db.sqlite"))
	if err != nil {
		w.fatalf("open for snapshot: %v", err)
	}
	defer func() { _ = db.Close() }()

	s := snapshot{epics: map[string]string{}, stories: map[string]string{}, tasks: map[int]string{}}
	w.scanPairs(db, `SELECT slug, status FROM epics`, func(k, v string) { s.epics[k] = v })
	w.scanPairs(db, `SELECT epic || '/' || id, status FROM stories`, func(k, v string) { s.stories[k] = v })
	w.scanPairs(db, `SELECT id, status FROM tasks`, func(k, v string) {
		id, convErr := strconv.Atoi(k)
		if convErr != nil {
			w.fatalf("task id %q: %v", k, convErr)
		}
		s.tasks[id] = v
	})

	return s
}

func (w *world) scanPairs(db *sql.DB, query string, add func(k, v string)) {
	w.t.Helper()

	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		w.fatalf("%s: %v", query, err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			w.fatalf("%s: %v", query, err)
		}
		add(k, v)
	}
	if err := rows.Err(); err != nil {
		w.fatalf("%s: %v", query, err)
	}
}

// ---- the invariant ----

// invariant is the check rapid runs before and after every action. Its
// three halves are the ones the package comment names.
func (w *world) invariant(*rapid.T) {
	w.t.Helper()

	rep, err := verify.Run(context.Background(), instanceDir, verify.Fast)
	if err != nil {
		w.fatalf("verify --fast: %v", err)
	}
	if len(rep.Red) > 0 {
		w.fatalf("verify --fast is red: %v", rep.Red)
	}

	cur := w.snapshot()
	w.checkMatrix(cur)
	w.checkModel(cur)
	w.prev = cur
}

// checkMatrix is TC-SW-20's "no matrix-illegal state is reachable" half. It
// reads two database snapshots and the transcribed triggers only — the
// model is deliberately not consulted, so a model that drifted could not
// mask a matrix violation.
func (w *world) checkMatrix(cur snapshot) {
	w.t.Helper()

	for slug, status := range cur.epics {
		if _, known := prop.EpicMatrix[status]; !known {
			w.fatalf("epic %s holds status %q, outside the declared domain", slug, status)
		}
		if before, existed := w.prev.epics[slug]; existed && !prop.MatrixAdmits(prop.EpicMatrix, before, status) {
			w.fatalf("epic %s moved %s -> %s, an edge epics_transition forbids", slug, before, status)
		}
	}
	for id, status := range cur.stories {
		if _, known := prop.StoryMatrix[status]; !known {
			w.fatalf("story %s holds status %q, outside the declared domain", id, status)
		}
		if before, existed := w.prev.stories[id]; existed && !prop.MatrixAdmits(prop.StoryMatrix, before, status) {
			w.fatalf("story %s moved %s -> %s, an edge stories_transition forbids", id, before, status)
		}
	}
	for id, status := range cur.tasks {
		if _, known := prop.TaskMatrix[status]; !known {
			w.fatalf("task #%d holds status %q, outside the declared domain", id, status)
		}
		if before, existed := w.prev.tasks[id]; existed && !prop.MatrixAdmits(prop.TaskMatrix, before, status) {
			w.fatalf("task #%d moved %s -> %s, an edge tasks_transition forbids", id, before, status)
		}
	}
	w.checkNoDisappearance(cur)
}

// checkNoDisappearance is the other half of "no illegal state": entity rows
// are never deleted (§5's no-delete triggers), so an entity present in the
// previous snapshot must still be present.
func (w *world) checkNoDisappearance(cur snapshot) {
	w.t.Helper()

	for slug := range w.prev.epics {
		if _, ok := cur.epics[slug]; !ok {
			w.fatalf("epic %s disappeared; entity rows are never deleted", slug)
		}
	}
	for id := range w.prev.stories {
		if _, ok := cur.stories[id]; !ok {
			w.fatalf("story %s disappeared; entity rows are never deleted", id)
		}
	}
	for id := range w.prev.tasks {
		if _, ok := cur.tasks[id]; !ok {
			w.fatalf("task #%d disappeared; entity rows are never deleted", id)
		}
	}
}

// checkModel asserts the database holds exactly the state the model
// predicts. It is the half that catches a verb doing the right transition
// on the wrong row.
func (w *world) checkModel(cur snapshot) {
	w.t.Helper()

	if len(cur.epics) != len(w.m.Epics) {
		w.fatalf("database holds %d epics, model %d", len(cur.epics), len(w.m.Epics))
	}
	for slug, e := range w.m.Epics {
		if got := cur.epics[slug]; got != e.Status {
			w.fatalf("epic %s is %q, model says %q", slug, got, e.Status)
		}
		for sid, want := range e.Stories {
			if got := cur.stories[slug+"/"+sid]; got != want {
				w.fatalf("story %s/%s is %q, model says %q", slug, sid, got, want)
			}
		}
	}
	if len(cur.tasks) != len(w.m.Tasks) {
		w.fatalf("database holds %d tasks, model %d", len(cur.tasks), len(w.m.Tasks))
	}
	for id, t := range w.m.Tasks {
		if got := cur.tasks[id]; got != t.Status {
			w.fatalf("task #%d is %q, model says %q", id, got, t.Status)
		}
	}
}

// ---- the action generator ----

// epicSlugs is the closed slug pool. Three is enough for the interactions
// that matter (one closed, one live, one spare) and small enough that the
// generator collides with an existing slug often, which is one of the
// refusals worth drawing.
var epicSlugs = []string{"alpha", "beta", "gamma"}

// step draws and applies one action. It draws the KIND from the set the
// model says is currently applicable, then only the parameters that kind
// needs: a generator that drew every parameter up front would burn rapid's
// entropy on choices the step throws away, and shrinking would report them.
func (w *world) step(t *rapid.T) {
	legal := w.legalKinds()
	illegal := w.illegalKinds()

	drawIllegal := len(illegal) > 0 && rapid.IntRange(0, illegalOdds-1).Draw(t, "refusal-step") == 0
	if drawIllegal {
		kind := rapid.SampledFrom(illegal).Draw(t, "illegal-kind")
		recordKind(kind)
		w.applyIllegal(t, kind)

		return
	}
	if len(legal) == 0 {
		return // nothing is applicable; the scenario simply gets a shorter tail
	}
	kind := rapid.SampledFrom(weighted(legal)).Draw(t, "kind")
	recordKind(kind)
	w.applyLegal(t, kind)
}

// actionsRun counts every verb invocation the state machine drove, across
// every generated scenario including the ones rapid replayed while
// shrinking. kindsRun is the same census per action kind.
// TestStateMachineTCSW20 reports both and asserts a floor on each, so the
// suite's DEPTH and BREADTH are evidence in the test output rather than
// claims in a comment: a change that quietly empties the generator fails
// here instead of passing in milliseconds.
var (
	actionsRun atomic.Int64
	kindsMu    sync.Mutex
	kindsRun   = map[string]int{}
)

// recordKind censuses one drawn action kind.
func recordKind(kind string) {
	kindsMu.Lock()
	defer kindsMu.Unlock()
	kindsRun[kind]++
}

// kindCensus renders the histogram, sorted, for the test log.
func kindCensus() (string, int) {
	kindsMu.Lock()
	defer kindsMu.Unlock()
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(kindsRun)) {
		fmt.Fprintf(&b, "\n  %-32s %d", k, kindsRun[k])
	}

	return b.String(), len(kindsRun)
}

// mustRun runs a LEGAL action: it must exit 0, and the model is advanced
// only after it did.
func (w *world) mustRun(argv ...string) {
	w.t.Helper()

	actionsRun.Add(1)
	w.log = append(w.log, strings.Join(argv, " "))
	r := w.run(argv...)
	if r.code != 0 {
		w.fatalf("legal action %v refused: exit %d: %s", argv, r.code, strings.TrimSpace(r.stderr))
	}
}

// mustRefuse runs an ILLEGAL action: it must exit non-zero AND leave the
// derived dump byte-identical, which is the strongest available statement
// that nothing at all was recorded.
func (w *world) mustRefuse(argv ...string) {
	w.t.Helper()

	if os.Getenv(redProofEnv) != "" {
		// The red fixture: the precondition filter is off, so this
		// matrix-illegal action is asserted to SUCCEED and the suite must
		// catch itself failing. See redProofEnv.
		w.mustRun(argv...)

		return
	}
	actionsRun.Add(1)
	w.log = append(w.log, "(refusal) "+strings.Join(argv, " "))
	before := w.readDump()
	r := w.run(argv...)
	if r.code == 0 {
		w.fatalf("illegal action %v was accepted: %s", argv, strings.TrimSpace(r.stdout))
	}
	if after := w.readDump(); after != before {
		w.fatalf("illegal action %v was refused (exit %d) but changed the dump", argv, r.code)
	}
}

func (w *world) readDump() string {
	w.t.Helper()

	b, err := os.ReadFile(filepath.Join(instanceDir, "dump.sql"))
	if err != nil {
		w.fatalf("read dump: %v", err)
	}

	return string(b)
}

// legalKinds enumerates the actions whose preconditions the model says
// hold right now. Every entry's precondition is the specification's, cited
// where it is not the bare transition matrix.
func (w *world) legalKinds() []string {
	var kinds []string
	add := func(k string, ok bool) {
		if ok {
			kinds = append(kinds, k)
		}
	}

	add("epic-create", len(w.m.Epics) < len(epicSlugs))
	add("task-create", true)

	for slug, e := range w.m.Epics {
		add("epic-activate", e.Status == prop.EpicBacklog || e.Status == prop.EpicPaused)
		add("epic-pause", e.Status == prop.EpicActive)
		add("epic-dissolve", w.m.Dissolvable(slug))
		add("epic-close", w.m.Closeable(slug))
		add("story-add", !e.Terminal())
		add("criteria-add", !e.Terminal())
		add("criteria-met", !e.Terminal() && w.unmetCriteria(slug) != nil)
		add("worklog-v-row", e.Status == prop.EpicClosed && e.ClosedByVerb)
		add("worklog-correct", w.correctable(slug) != nil)
		add("link-epic", true)
		if e.Terminal() {
			continue
		}
		for _, st := range e.Stories {
			add("story-ready", st == prop.StoryPlanned)
			add("story-start", st == prop.StoryReady && !w.m.WIPTaken(slug))
			add("story-block", st == prop.StoryPlanned || st == prop.StoryReady || st == prop.StoryInProgress)
			add("story-unblock", st == prop.StoryBlocked)
			add("story-done", st == prop.StoryInProgress)
			add("story-dissolve", st != prop.StoryDone && st != prop.StoryDissolved)
		}
	}
	for id, t := range w.m.Tasks {
		add("task-set-status", len(w.legalTargets(id)) > 0)
		add("task-park", !t.Parked && (t.Status == prop.TaskOpen || t.Status == prop.TaskTriage))
		add("task-unpark", t.Parked)
		add("task-reopen", w.reopenable(id))
		add("rel-add", len(w.relCandidates()) > 0)
		add("link-task", true)
	}

	return dedup(kinds)
}

// illegalKinds enumerates refusals the model can construct RIGHT NOW. Each
// is a cell the transition tables or the verb guards mark as a refusal, so
// the expectation is "non-zero exit, nothing recorded" and not a message
// shape — §6.3 is illustrative, not a message contract.
func (w *world) illegalKinds() []string {
	var kinds []string
	add := func(k string, ok bool) {
		if ok {
			kinds = append(kinds, k)
		}
	}

	add("x-epic-create-duplicate", len(w.m.Epics) > 0)
	for slug, e := range w.m.Epics {
		add("x-epic-activate-terminal", e.Terminal())
		add("x-epic-pause-backlog", e.Status == prop.EpicBacklog)
		add("x-epic-close-backlog", e.Status == prop.EpicBacklog)
		add("x-story-add-terminal", e.Terminal())
		add("x-criteria-add-terminal", e.Terminal())
		add("x-story-start-wip", w.m.WIPTaken(slug) && w.readyStory(slug) != "")
		if e.Terminal() {
			continue
		}
		for _, st := range e.Stories {
			add("x-story-start-not-ready", st == prop.StoryPlanned || st == prop.StoryBlocked)
			add("x-story-done-not-in-progress", st != prop.StoryInProgress)
			add("x-story-unblock-not-blocked", st != prop.StoryBlocked)
		}
	}
	for _, t := range w.m.Tasks {
		add("x-task-terminal-to-open", terminalTask(t.Status))
		add("x-task-reopen-not-terminal", !terminalTask(t.Status) && t.Status != prop.TaskLabel)
		add("x-task-done-without-note", t.Status == prop.TaskOpen || t.Status == prop.TaskTriage)
	}
	add("x-rel-self-edge", len(w.m.Tasks) > 0)
	// `worklog add` with a bare episode row is refused whatever the epic's
	// state (§6.2: the two sanctioned forms are V-rows and corrections), so
	// the only precondition is that some epic exists to name.
	add("x-worklog-episode-row", len(w.m.Epics) > 0)
	add("x-epic-unknown-slug", true)

	return dedup(kinds)
}

// drawWeight biases the kind draw towards the actions that move an entity
// UP the ladder, because uniform sampling makes the deep states almost
// unreachable: `epic close` needs two terminal stories, every criterion met
// and no open homed task, and a generator that draws `create` as often as
// `done` runs out of steps before it gets there. Unweighted kinds keep
// weight 1, so nothing becomes unreachable; the census the test logs is
// where the effect is visible.
//
// `epic dissolve` is deliberately NOT weighted: it is the shortcut to a
// terminal epic, and weighting it starves the ladder it bypasses.
var drawWeight = map[string]int{
	"epic-activate":  2,
	"story-ready":    3,
	"story-start":    3,
	"story-done":     4,
	"story-dissolve": 2,
	"criteria-met":   4,
	"epic-close":     8,
	"worklog-v-row":  3,
}

// weighted expands a candidate list according to drawWeight.
func weighted(kinds []string) []string {
	out := make([]string, 0, len(kinds)*2)
	for _, k := range kinds {
		n := max(drawWeight[k], 1)
		for range n {
			out = append(out, k)
		}
	}

	return out
}

func terminalTask(status string) bool {
	return status == prop.TaskDone || status == prop.TaskWontDo || status == prop.TaskDuplicate
}

// dedup returns the distinct kinds in SORTED order. The sort is
// load-bearing, not cosmetic: legalKinds and illegalKinds walk Go maps,
// whose iteration order is randomised per run, and the result feeds a
// rapid.SampledFrom — so an unsorted list would make the same draw select a
// different action on a replay and rapid's fail files would be worthless.
func dedup(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	slices.Sort(out)

	return out
}

// ---- legal actions ----

func (w *world) applyLegal(t *rapid.T, kind string) {
	switch kind {
	case "epic-create":
		w.doEpicCreate(t)
	case "epic-activate":
		w.doEpicTransition(t, "activate", prop.EpicActive,
			[]string{prop.EpicBacklog, prop.EpicPaused})
	case "epic-pause":
		w.doEpicTransition(t, "pause", prop.EpicPaused, []string{prop.EpicActive})
	case "epic-dissolve":
		w.doEpicDissolve(t)
	case "epic-close":
		w.doEpicClose(t)
	case "story-add":
		w.doStoryAdd(t)
	case "story-ready":
		w.doStoryMove(t, "ready", prop.StoryReady, []string{prop.StoryPlanned}, "")
	case "story-start":
		w.doStoryStart(t)
	case "story-block":
		w.doStoryMove(t, "block", prop.StoryBlocked,
			[]string{prop.StoryPlanned, prop.StoryReady, prop.StoryInProgress}, "BLOCKED-ON-OWNER")
	case "story-unblock":
		w.doStoryMove(t, "unblock", prop.StoryReady, []string{prop.StoryBlocked}, "")
	case "story-done":
		w.doStoryDone(t)
	case "story-dissolve":
		w.doStoryMove(t, "dissolve", prop.StoryDissolved,
			[]string{prop.StoryPlanned, prop.StoryReady, prop.StoryBlocked, prop.StoryInProgress},
			prop.StoryDissolved)
	case "criteria-add":
		w.doCriteriaAdd(t)
	case "criteria-met":
		w.doCriteriaMet(t)
	case "task-create":
		w.doTaskCreate(t)
	case "task-set-status":
		w.doSetStatus(t)
	case "task-park":
		w.doPark(t)
	case "task-unpark":
		w.doUnpark(t)
	case "task-reopen":
		w.doReopen(t)
	case "rel-add":
		w.doRelAdd(t)
	case "link-task", "link-epic":
		w.doLink(t, kind == "link-epic")
	case "worklog-v-row":
		w.doVRow(t)
	case "worklog-correct":
		w.doCorrection(t)
	default:
		w.fatalf("unknown legal kind %q", kind)
	}
}

func (w *world) doEpicCreate(t *rapid.T) {
	var free []string
	for _, s := range epicSlugs {
		if _, taken := w.m.Epics[s]; !taken {
			free = append(free, s)
		}
	}
	slug := rapid.SampledFrom(free).Draw(t, "new-epic")
	w.mustRun("epic", "create", slug, "--goal", "goal for "+slug)
	w.m.Epics[slug] = &prop.Epic{
		Status: prop.EpicBacklog, Stories: map[string]string{}, NextStory: 1,
		Met: map[int]bool{}, NextV: 1,
	}
}

func (w *world) doEpicTransition(t *rapid.T, sub, target string, from []string) {
	slug := w.pickEpic(t, "epic-"+sub, func(e *prop.Epic) bool { return slices.Contains(from, e.Status) })
	argv := []string{"epic", sub, slug}
	if sub == "pause" {
		argv = append(argv, "--why", "paused by the property suite")
	}
	w.mustRun(argv...)
	w.m.Epics[slug].Status = target
}

func (w *world) doEpicDissolve(t *rapid.T) {
	slug := w.pickEpic(t, "epic-dissolve", func(e *prop.Epic) bool { return w.m.Dissolvable(keyOf(w.m, e)) })
	w.mustRun("epic", "dissolve", slug, "--why", "dissolved by the property suite")
	e := w.m.Epics[slug]
	e.Status = prop.EpicDissolved
	// The cascade dissolves every non-terminal story, each with its own
	// worklog row (§6.2). The ORDER matters and is the verb's: it selects
	// `ORDER BY id`, so the seq numbers it allocates follow the story ids
	// lexicographically. Walking the model's map instead made the model's
	// seq numbers depend on Go's randomised map order, which the property
	// suite caught as a `--corrects` row naming the wrong story.
	for _, sid := range sortedStoryIDs(e.Stories) {
		st := e.Stories[sid]
		if st == prop.StoryPlanned || st == prop.StoryReady || st == prop.StoryBlocked {
			e.Stories[sid] = prop.StoryDissolved
			e.Worklog = append(e.Worklog, prop.WorklogRow{
				Seq: len(e.Worklog) + 1, Story: sid, State: prop.StoryDissolved,
			})
		}
	}
}

func (w *world) doEpicClose(t *rapid.T) {
	slug := w.pickEpic(t, "epic-close", func(e *prop.Epic) bool { return w.m.Closeable(keyOf(w.m, e)) })
	w.mustRun("epic", "close", slug)
	w.m.Epics[slug].Status = prop.EpicClosed
	w.m.Epics[slug].ClosedByVerb = true
}

func (w *world) doStoryAdd(t *rapid.T) {
	slug := w.pickEpic(t, "story-add", func(e *prop.Epic) bool { return !e.Terminal() })
	e := w.m.Epics[slug]
	sid := "S" + strconv.Itoa(e.NextStory)
	w.mustRun("story", "add", slug, "--title", "story "+sid+" of "+slug)
	e.Stories[sid] = prop.StoryPlanned
	e.NextStory++
}

// doStoryMove drives the five story transitions that share moveStory's
// shape: pick a story in one of the declared sources, run the sub, record
// the target and the episode row the transition appends (empty = none).
func (w *world) doStoryMove(t *rapid.T, sub, target string, sources []string, episode string) {
	slug, sid := w.pickStory(t, "story-"+sub, func(e *prop.Epic, _ string, st string) bool {
		return !e.Terminal() && slices.Contains(sources, st)
	})
	argv := []string{"story", sub, slug, sid}
	switch sub {
	case "block":
		argv = append(argv, "--reason", "blocked by the property suite")
	case "unblock":
		argv = append(argv, "--resolution", "unblocked by the property suite")
	case "dissolve":
		argv = append(argv, "--why", "dissolved by the property suite")
	}
	w.mustRun(argv...)
	e := w.m.Epics[slug]
	e.Stories[sid] = target
	if episode != "" {
		e.Worklog = append(e.Worklog, prop.WorklogRow{Seq: len(e.Worklog) + 1, Story: sid, State: episode})
	}
}

func (w *world) doStoryStart(t *rapid.T) {
	slug, sid := w.pickStory(t, "story-start", func(e *prop.Epic, slug string, st string) bool {
		return !e.Terminal() && st == prop.StoryReady && !w.m.WIPTaken(slug)
	})
	w.mustRun("story", "start", slug, sid)
	e := w.m.Epics[slug]
	e.Stories[sid] = prop.StoryInProgress
	e.Worklog = append(e.Worklog, prop.WorklogRow{
		Seq: len(e.Worklog) + 1, Story: sid, State: prop.StoryInProgress,
	})
}

func (w *world) doStoryDone(t *rapid.T) {
	slug, sid := w.pickStory(t, "story-done", func(e *prop.Epic, _ string, st string) bool {
		return !e.Terminal() && st == prop.StoryInProgress
	})
	// --commits cites the scratch repository's own head, so R5's post-hoc
	// resolution is exercised for real rather than skipped by a `legacy:`
	// cell.
	w.mustRun("story", "done", slug, sid, "--commits", w.head, "--gate", "go test ./...")
	e := w.m.Epics[slug]
	e.Stories[sid] = prop.StoryDone
	e.Worklog = append(e.Worklog, prop.WorklogRow{Seq: len(e.Worklog) + 1, Story: sid, State: prop.StoryDone})
}

func (w *world) doCriteriaAdd(t *rapid.T) {
	slug := w.pickEpic(t, "criteria-add", func(e *prop.Epic) bool { return !e.Terminal() })
	e := w.m.Epics[slug]
	// Owner-attested only: a runnable `$ ` criterion would put a shell
	// subprocess inside every close, which is cost without coverage here.
	w.mustRun("criteria", "add", slug, "--text", "attested criterion "+strconv.Itoa(e.Criteria+1))
	e.Criteria++
}

func (w *world) doCriteriaMet(t *rapid.T) {
	slug := w.pickEpic(t, "criteria-met", func(e *prop.Epic) bool {
		return !e.Terminal() && w.unmetCriteria(keyOf(w.m, e)) != nil
	})
	seq := rapid.SampledFrom(w.unmetCriteria(slug)).Draw(t, "criterion")
	w.mustRun("criteria", "met", slug, strconv.Itoa(seq), "--evidence", "attested by the property suite")
	w.m.Epics[slug].Met[seq] = true
}

func (w *world) doTaskCreate(t *rapid.T) {
	status := rapid.SampledFrom([]string{prop.TaskOpen, prop.TaskInReview, prop.TaskTriage}).
		Draw(t, "create-status")
	id := w.m.NextTask
	argv := []string{"create", "--title", "task " + strconv.Itoa(id), "--status", status}
	home := ""
	// Homing is drawn sparingly. An OPEN / IN-REVIEW / NEEDS-TRIAGE task
	// homed to an epic blocks close condition (4) until it goes terminal,
	// and homing half the tasks made a reachable `epic close` practically
	// unreachable inside a generated sequence — measured, and the census
	// this test logs is the measurement.
	if homes := w.openEpics(); len(homes) > 0 && rapid.IntRange(0, homedOdds-1).Draw(t, "homed") == 0 {
		home = rapid.SampledFrom(homes).Draw(t, "home-epic")
		argv = append(argv, "--epic", home)
	}
	w.mustRun(argv...)
	w.m.Tasks[id] = &prop.Task{Status: status, Epic: home}
	w.m.NextTask++
}

func (w *world) doSetStatus(t *rapid.T) {
	id := w.pickTask(t, "set-status-task", func(i int, _ *prop.Task) bool { return len(w.legalTargets(i)) > 0 })
	target := rapid.SampledFrom(w.legalTargets(id)).Draw(t, "set-status-target")
	argv := []string{"set-status", strconv.Itoa(id), target, "--note", "moved to " + target}
	task := w.m.Tasks[id]
	if target == prop.TaskDuplicate {
		canon := rapid.SampledFrom(w.dupCandidates(id)).Draw(t, "dup-of")
		argv = append(argv, "--dup-of", strconv.Itoa(canon))
		task.DupOf = canon
		w.m.Links = append(w.m.Links, prop.Link{From: id, Type: "duplicates", To: canon})
	}
	w.mustRun(argv...)
	task.Status = target
	task.Parked = false // any status transition clears parked (§5.5)
}

func (w *world) doPark(t *rapid.T) {
	id := w.pickTask(t, "park-task", func(_ int, task *prop.Task) bool {
		return !task.Parked && (task.Status == prop.TaskOpen || task.Status == prop.TaskTriage)
	})
	w.mustRun("park", strconv.Itoa(id), "--why", "deferred by the property suite")
	w.m.Tasks[id].Parked = true
}

func (w *world) doUnpark(t *rapid.T) {
	id := w.pickTask(t, "unpark-task", func(_ int, task *prop.Task) bool { return task.Parked })
	w.mustRun("unpark", strconv.Itoa(id))
	w.m.Tasks[id].Parked = false
}

func (w *world) doReopen(t *rapid.T) {
	id := w.pickTask(t, "reopen-task", func(i int, _ *prop.Task) bool { return w.reopenable(i) })
	w.mustRun("reopen", strconv.Itoa(id), "--why", "reopened by the property suite")
	task := w.m.Tasks[id]
	if task.Status == prop.TaskDuplicate {
		w.dropLink(id, "duplicates")
	}
	task.Status = prop.TaskOpen
	task.DupOf = 0
	task.Parked = false
}

func (w *world) doRelAdd(t *rapid.T) {
	cand := w.relCandidates()
	edge := rapid.SampledFrom(cand).Draw(t, "rel-edge")
	w.mustRun("rel", "add", strconv.Itoa(edge.From), edge.Type, strconv.Itoa(edge.To))
	w.m.Links = append(w.m.Links, edge)
}

func (w *world) doLink(t *rapid.T, toEpic bool) {
	if toEpic && len(w.m.Epics) == 0 {
		return
	}
	if !toEpic && len(w.m.Tasks) == 0 {
		return
	}
	w.m.Artifacts++
	rel := "note-" + strconv.Itoa(w.m.Artifacts) + ".md"
	// R3 wants the file on disk for a non-ephemeral class; `research` is one
	// of init's seeded roots, under the instance (.selftracked/docs/research).
	path := filepath.Join(w.dir, ".selftracked", "docs", "research", rel)
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		w.fatalf("artifact dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("# "+rel+"\n"), fileMode); err != nil {
		w.fatalf("artifact file: %v", err)
	}
	var target string
	if toEpic {
		target = "epic:" + rapid.SampledFrom(sortedKeys(w.m.Epics)).Draw(t, "link-epic-target")
	} else {
		target = strconv.Itoa(rapid.SampledFrom(sortedTaskIDs(w.m.Tasks)).Draw(t, "link-task-target"))
	}
	w.mustRun("link", target, "research:"+rel, "--role", "evidence")
}

func (w *world) doVRow(t *rapid.T) {
	slug := w.pickEpic(t, "v-row-epic", func(e *prop.Epic) bool {
		return e.Status == prop.EpicClosed && e.ClosedByVerb
	})
	e := w.m.Epics[slug]
	story := "V-" + strconv.Itoa(e.NextV)
	w.mustRun("worklog", "add", slug, "--story", story, "--state", prop.StoryDone,
		"--note", "post-close validation")
	e.NextV++
	e.Worklog = append(e.Worklog, prop.WorklogRow{Seq: len(e.Worklog) + 1, Story: story, State: prop.StoryDone})
}

func (w *world) doCorrection(t *rapid.T) {
	slug := w.pickEpic(t, "correction-epic", func(e *prop.Epic) bool {
		return w.correctable(keyOf(w.m, e)) != nil
	})
	rows := w.correctable(slug)
	row := rapid.SampledFrom(rows).Draw(t, "corrected-row")
	e := w.m.Epics[slug]
	w.mustRun("worklog", "add", slug, "--story", row.Story, "--state", row.State,
		"--corrects", strconv.Itoa(row.Seq), "--note", "corrected by the property suite")
	e.Worklog = append(e.Worklog, prop.WorklogRow{
		Seq: len(e.Worklog) + 1, Story: row.Story, State: row.State, Correction: true,
	})
}

// ---- illegal actions ----

func (w *world) applyIllegal(t *rapid.T, kind string) {
	switch kind {
	case "x-epic-create-duplicate":
		slug := rapid.SampledFrom(sortedKeys(w.m.Epics)).Draw(t, "dup-slug")
		w.mustRefuse("epic", "create", slug, "--goal", "a second goal")
	case "x-epic-activate-terminal":
		slug := w.pickEpic(t, "terminal-epic", func(e *prop.Epic) bool { return e.Terminal() })
		w.mustRefuse("epic", "activate", slug)
	case "x-epic-pause-backlog":
		slug := w.pickEpic(t, "backlog-epic", func(e *prop.Epic) bool { return e.Status == prop.EpicBacklog })
		w.mustRefuse("epic", "pause", slug, "--why", "not from BACKLOG")
	case "x-epic-close-backlog":
		slug := w.pickEpic(t, "backlog-epic-close", func(e *prop.Epic) bool { return e.Status == prop.EpicBacklog })
		w.mustRefuse("epic", "close", slug)
	case "x-story-add-terminal":
		slug := w.pickEpic(t, "terminal-epic-story", func(e *prop.Epic) bool { return e.Terminal() })
		w.mustRefuse("story", "add", slug, "--title", "a story after the close")
	case "x-criteria-add-terminal":
		slug := w.pickEpic(t, "terminal-epic-criteria", func(e *prop.Epic) bool { return e.Terminal() })
		w.mustRefuse("criteria", "add", slug, "--text", "a criterion after the close")
	case "x-story-start-wip":
		slug := w.pickEpic(t, "wip-epic", func(e *prop.Epic) bool {
			return w.m.WIPTaken(keyOf(w.m, e)) && w.readyStory(keyOf(w.m, e)) != ""
		})
		w.mustRefuse("story", "start", slug, w.readyStory(slug))
	case "x-story-start-not-ready":
		slug, sid := w.pickStory(t, "not-ready-story", func(e *prop.Epic, _ string, st string) bool {
			return !e.Terminal() && (st == prop.StoryPlanned || st == prop.StoryBlocked)
		})
		w.mustRefuse("story", "start", slug, sid)
	case "x-story-done-not-in-progress":
		slug, sid := w.pickStory(t, "not-started-story", func(e *prop.Epic, _ string, st string) bool {
			return !e.Terminal() && st != prop.StoryInProgress
		})
		w.mustRefuse("story", "done", slug, sid, "--commits", w.head, "--gate", "g")
	case "x-story-unblock-not-blocked":
		slug, sid := w.pickStory(t, "not-blocked-story", func(e *prop.Epic, _ string, st string) bool {
			return !e.Terminal() && st != prop.StoryBlocked
		})
		w.mustRefuse("story", "unblock", slug, sid, "--resolution", "nothing blocked it")
	case "x-task-terminal-to-open":
		id := w.pickTask(t, "terminal-task", func(_ int, task *prop.Task) bool { return terminalTask(task.Status) })
		w.mustRefuse("set-status", strconv.Itoa(id), prop.TaskOpen, "--note", "terminal to OPEN is reopen's job")
	case "x-task-reopen-not-terminal":
		id := w.pickTask(t, "live-task", func(_ int, task *prop.Task) bool {
			return !terminalTask(task.Status) && task.Status != prop.TaskLabel
		})
		w.mustRefuse("reopen", strconv.Itoa(id), "--why", "it was never closed")
	case "x-task-done-without-note":
		id := w.pickTask(t, "note-less-task", func(_ int, task *prop.Task) bool {
			return task.Status == prop.TaskOpen || task.Status == prop.TaskTriage
		})
		w.mustRefuse("set-status", strconv.Itoa(id), prop.TaskDone)
	case "x-rel-self-edge":
		id := rapid.SampledFrom(sortedTaskIDs(w.m.Tasks)).Draw(t, "self-edge-task")
		w.mustRefuse("rel", "add", strconv.Itoa(id), "relates", strconv.Itoa(id))
	case "x-worklog-episode-row":
		slug := rapid.SampledFrom(sortedKeys(w.m.Epics)).Draw(t, "episode-epic")
		w.mustRefuse("worklog", "add", slug, "--story", "S1", "--state", prop.StoryInProgress)
	case "x-epic-unknown-slug":
		w.mustRefuse("epic", "activate", "no-such-epic")
	default:
		w.fatalf("unknown illegal kind %q", kind)
	}
}

// ---- model queries the generator needs ----

// legalTargets is the set of `set-status` targets that are BOTH matrix-legal
// and accepted by the verb's own guards: terminal→OPEN belongs to `reopen`,
// LABEL is in no clause of the matrix, and DUPLICATE additionally needs a
// canonical the pairing rules admit.
func (w *world) legalTargets(id int) []string {
	task := w.m.Tasks[id]
	var out []string
	for _, target := range prop.TaskMatrix[task.Status] {
		if target == prop.TaskOpen && terminalTask(task.Status) {
			continue // reopen's edge, refused here by design (§6.2)
		}
		if target == prop.TaskDuplicate && len(w.dupCandidates(id)) == 0 {
			continue
		}
		out = append(out, target)
	}

	return out
}

// dupCandidates is `set-status DUPLICATE --dup-of`'s admissible canonicals:
// a SMALLER id (dup_of never points forward — the dump inserts tasks in id
// order), not itself DUPLICATE, and the task being marked must not already
// be somebody's canonical.
func (w *world) dupCandidates(id int) []int {
	if w.m.IsCanonicalOf(id) {
		return nil
	}
	var out []int
	for other := 1; other < id; other++ {
		t, ok := w.m.Tasks[other]
		if !ok || t.Status == prop.TaskDuplicate {
			continue
		}
		out = append(out, other)
	}

	return out
}

// reopenable: `reopen` takes terminal tasks only, and refuses one homed to
// a terminal epic (§6.4).
func (w *world) reopenable(id int) bool {
	task := w.m.Tasks[id]
	if !terminalTask(task.Status) {
		return false
	}
	if task.Epic == "" {
		return true
	}

	return !w.m.Epics[task.Epic].Terminal()
}

// relCandidates lists the `rel add` edges the verb accepts today: distinct
// endpoints, no existing edge, and for the directed types no LABEL or
// DUPLICATE target and no cycle within that type (§5.6).
func (w *world) relCandidates() []prop.Link {
	ids := sortedTaskIDs(w.m.Tasks)
	var out []prop.Link
	for _, from := range ids {
		for _, to := range ids {
			if from == to {
				continue
			}
			for _, typ := range []string{"relates", "depends", "supersedes"} {
				if w.m.HasLink(from, typ, to) {
					continue
				}
				if typ != "relates" {
					target := w.m.Tasks[to]
					if target.Status == prop.TaskLabel || target.Status == prop.TaskDuplicate {
						continue
					}
					if w.m.DependsReaches(typ, from, to) {
						continue
					}
				}
				out = append(out, prop.Link{From: from, Type: typ, To: to})
			}
		}
	}

	return out
}

// unmetCriteria lists the attested criteria of an epic that `criteria met`
// can still flip.
func (w *world) unmetCriteria(slug string) []int {
	e, ok := w.m.Epics[slug]
	if !ok {
		return nil
	}
	var out []int
	for seq := 1; seq <= e.Criteria; seq++ {
		if !e.Met[seq] {
			out = append(out, seq)
		}
	}

	return out
}

// correctable lists the ORIGINAL story episodes a `--corrects` row may
// target (§7 R4: same story, same state, smaller seq, not itself a
// correction).
func (w *world) correctable(slug string) []prop.WorklogRow {
	e, ok := w.m.Epics[slug]
	if !ok {
		return nil
	}
	var out []prop.WorklogRow
	for _, row := range e.Worklog {
		if !row.Correction && strings.HasPrefix(row.Story, "S") {
			out = append(out, row)
		}
	}

	return out
}

// readyStory names one READY story of the epic, or "" when it has none.
func (w *world) readyStory(slug string) string {
	for _, sid := range sortedStoryIDs(w.m.Epics[slug].Stories) {
		if w.m.Epics[slug].Stories[sid] == prop.StoryReady {
			return sid
		}
	}

	return ""
}

// openEpics lists the epics `create --epic` may home a task to.
func (w *world) openEpics() []string {
	var out []string
	for _, slug := range sortedKeys(w.m.Epics) {
		if !w.m.Epics[slug].Terminal() {
			out = append(out, slug)
		}
	}

	return out
}

func (w *world) dropLink(from int, typ string) {
	kept := w.m.Links[:0]
	for _, l := range w.m.Links {
		if l.From != from || l.Type != typ {
			kept = append(kept, l)
		}
	}
	w.m.Links = kept
}

// ---- deterministic pickers ----
//
// Every picker iterates a SORTED key list, never a map, so the same draw
// sequence selects the same entity on a replay. Map iteration order is
// randomised in Go, and a generator that read it would make rapid's fail
// files worthless.

func (w *world) pickEpic(t *rapid.T, label string, ok func(*prop.Epic) bool) string {
	var cand []string
	for _, slug := range sortedKeys(w.m.Epics) {
		if ok(w.m.Epics[slug]) {
			cand = append(cand, slug)
		}
	}
	if len(cand) == 0 {
		w.fatalf("%s: no candidate epic, but the kind was offered", label)
	}

	return rapid.SampledFrom(cand).Draw(t, label)
}

func (w *world) pickStory(t *rapid.T, label string, ok func(*prop.Epic, string, string) bool) (string, string) {
	var cand []string
	for _, slug := range sortedKeys(w.m.Epics) {
		e := w.m.Epics[slug]
		for _, sid := range sortedStoryIDs(e.Stories) {
			if ok(e, slug, e.Stories[sid]) {
				cand = append(cand, slug+"/"+sid)
			}
		}
	}
	if len(cand) == 0 {
		w.fatalf("%s: no candidate story, but the kind was offered", label)
	}
	pick := rapid.SampledFrom(cand).Draw(t, label)
	slug, sid, _ := strings.Cut(pick, "/")

	return slug, sid
}

func (w *world) pickTask(t *rapid.T, label string, ok func(int, *prop.Task) bool) int {
	var cand []int
	for _, id := range sortedTaskIDs(w.m.Tasks) {
		if ok(id, w.m.Tasks[id]) {
			cand = append(cand, id)
		}
	}
	if len(cand) == 0 {
		w.fatalf("%s: no candidate task, but the kind was offered", label)
	}

	return rapid.SampledFrom(cand).Draw(t, label)
}

// keyOf recovers an epic's slug from its record; the model is small enough
// that the linear scan is free, and it keeps the predicate signatures the
// callers already read.
func keyOf(m *prop.Model, want *prop.Epic) string {
	for slug, e := range m.Epics {
		if e == want {
			return slug
		}
	}

	return ""
}

func sortedKeys(m map[string]*prop.Epic) []string {
	return slices.Sorted(maps.Keys(m))
}

// sortedStoryIDs orders story ids the way SQLite orders the TEXT column —
// lexicographically, so S10 sorts between S1 and S2. That is the order
// `epic dissolve`'s `ORDER BY id` cascade allocates worklog seqs in, and
// the model has to allocate them the same way.
func sortedStoryIDs(m map[string]string) []string {
	return slices.Sorted(maps.Keys(m))
}

func sortedTaskIDs(m map[int]*prop.Task) []int {
	return slices.Sorted(maps.Keys(m))
}

// ---- the tests ----

// TestStateMachineTCSW20 is design case TC-SW-20. The subtest carries the
// case id because the harness maps ids to tests by name.
func TestStateMachineTCSW20(t *testing.T) {
	base := t.TempDir()
	root, err := os.Getwd()
	require.NoError(t, err)
	// Backstop: if a scenario's own restore is ever skipped, the package's
	// working directory is still the one the runner started in. t.Chdir
	// cannot serve here — it would move the directory now, and the whole
	// point is that the package root is where rapid writes its fail file.
	//nolint:usetesting // a restore-only cleanup, not a chdir for this test
	t.Cleanup(func() { _ = os.Chdir(root) })

	t.Run("TC-SW-20", rapid.MakeCheck(func(rt *rapid.T) {
		scenario(rt, base, root)
	}))

	// The depth report and its floor. The floor is deliberately far below
	// the observed number — it guards against an empty generator, not
	// against rapid's own sequence-length distribution.
	total := actionsRun.Load()
	checks := flag.Lookup("rapid.checks").Value.String()
	census, distinct := kindCensus()
	t.Logf("TC-SW-20 drove %d verb invocations across %s generated scenarios; %d distinct action kinds:%s",
		total, checks, distinct, census)
	require.Greaterf(t, total, int64(propChecks), "the generator produced only %d actions", total)
	// The breadth floor. It is well below the ~35 kinds the generator
	// declares, because which kinds become APPLICABLE depends on the drawn
	// sequence; it is high enough that a generator reduced to creating
	// tasks fails here.
	const minKinds = 12
	require.GreaterOrEqualf(t, distinct, minKinds, "only %d action kinds were ever drawn", distinct)
}

// scenario is one generated sequence.
//
// The chdir/restore pair is a plain defer rather than a testing cleanup for
// a load-bearing reason: t.Chdir restores through a testing.T cleanup,
// which runs only after rapid has already written its fail file, so the
// fail file would land inside the scenario's temp directory and be deleted
// with it. A defer here runs before rapid persists anything, so the fail
// file lands in the package's own testdata/rapid/ where a replay finds it
// (TC-SW-21). The scenario directory is os.MkdirTemp under the test's
// TempDir for the mirror-image reason: one *testing.T drives hundreds of
// scenarios, and *rapid.T has no TempDir of its own.
func scenario(rt *rapid.T, base, root string) {
	dir, err := os.MkdirTemp(base, "scenario-")
	if err != nil {
		rt.Fatalf("scenario dir: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		rt.Fatalf("chdir into the scenario: %v", err)
	}
	defer func() { _ = os.Chdir(root) }()

	w := newWorldIn(rt, dir)

	rt.Repeat(map[string]func(*rapid.T){
		"":     w.invariant,
		"step": w.step,
	})

	// The end-of-scenario obligation: the FULL verify — R1's serialization
	// and loader round trip, R2/R3's filesystem rules, R5's git resolution.
	rep, err := verify.Run(context.Background(), instanceDir, verify.Full)
	if err != nil {
		w.fatalf("verify (full): %v", err)
	}
	if len(rep.Red) > 0 {
		w.fatalf("verify (full) is red: %v", rep.Red)
	}
}

// newWorldIn builds the scenario's tracker: a git repository with one
// commit, an initialised tracker, and the model of that state. The caller
// has already made dir the working directory, which is where every verb
// resolves `.selftracked` from.
func newWorldIn(rt *rapid.T, dir string) *world {
	head, err := scratch.SeedGitRepo(dir)
	if err != nil {
		rt.Fatalf("seed git: %v", err)
	}
	reg, err := scratch.Catalog()
	if err != nil {
		rt.Fatalf("catalog: %v", err)
	}
	cli.VersionGate = migrate.CLIGate

	w := &world{t: rt, dir: dir, reg: reg, m: prop.NewModel(), head: head}
	if r := w.run("init"); r.code != 0 {
		rt.Fatalf("init: exit %d: %s", r.code, r.stderr)
	}
	w.prev = w.snapshot()

	return w
}

// TestFailureReplayTCSW21 is design case TC-SW-21: a failure shrinks to a
// minimal action sequence and replays from the persisted failure file.
//
// It drives rapid's real persistence machinery against a deliberately
// failing property, inside a scratch working directory so no fail file is
// ever written into the repository. The recording TB stands in for
// *testing.T: rapid calls FailNow on it, which is why each Check runs on
// its own goroutine.
func TestFailureReplayTCSW21(t *testing.T) {
	t.Run("TC-SW-21", func(t *testing.T) {
		t.Chdir(t.TempDir())

		// The property: draw a bounded int and fail above a threshold. The
		// minimal counterexample is exactly the threshold, which is what
		// makes "shrinks to a minimal case" an assertion rather than a
		// description.
		const threshold = 50
		prop := func(rt *rapid.T) {
			if n := rapid.IntRange(0, 100).Draw(rt, "n"); n >= threshold {
				rt.Fatalf("n=%d is at or above the threshold", n)
			}
		}

		first := runRecorded(t, "TestReplayFixture", prop)
		require.True(t, first.failed, "the fixture property must fail")
		require.Contains(t, strings.Join(first.lines, "\n"), "n=50",
			"rapid must shrink to the minimal counterexample")

		pattern := filepath.Join("testdata", "rapid", "TestReplayFixture", "*.fail")
		files, err := filepath.Glob(pattern)
		require.NoError(t, err)
		require.Len(t, files, 1, "rapid must persist exactly one fail file at %s", pattern)

		body, err := os.ReadFile(files[0])
		require.NoError(t, err)
		require.Contains(t, string(body), "n=50", "the fail file must carry the shrunk case")

		// Replay 1: the automatic one. A second run of the same test NAME
		// globs the persisted file and replays it before generating
		// anything new.
		second := runRecorded(t, "TestReplayFixture", prop)
		require.True(t, second.failed, "the persisted failure must replay")
		require.Contains(t, strings.Join(second.lines, "\n"), files[0],
			"the replay must name the fail file it came from")

		// Replay 2: the explicit one, the form a developer types.
		setFlag(t, "rapid.failfile", files[0])
		third := runRecorded(t, "TestExplicitReplay", prop)
		require.True(t, third.failed, "-rapid.failfile must replay the persisted case")
	})
}

// setFlag sets a global flag for the length of one test. The restore rides
// t.Cleanup rather than a defer, so a failing require cannot leak the value
// into the next test.
func setFlag(t *testing.T, name, value string) {
	t.Helper()

	f := flag.Lookup(name)
	require.NotNil(t, f, "flag %s is not registered", name)
	old := f.Value.String()
	require.NoError(t, f.Value.Set(value))
	t.Cleanup(func() { _ = f.Value.Set(old) })
}

// recordingTB is a rapid.TB that records instead of failing, so a test can
// assert that a property FAILED without failing itself.
type recordingTB struct {
	mu     sync.Mutex
	name   string
	failed bool
	lines  []string
}

func (r *recordingTB) Helper()      {}
func (r *recordingTB) Name() string { return r.name }

func (r *recordingTB) Logf(format string, args ...any) { r.record(fmt.Sprintf(format, args...)) }
func (r *recordingTB) Log(args ...any)                 { r.record(fmt.Sprint(args...)) }
func (r *recordingTB) Errorf(format string, args ...any) {
	r.record(fmt.Sprintf(format, args...))
	r.Fail()
}

func (r *recordingTB) Error(args ...any) {
	r.record(fmt.Sprint(args...))
	r.Fail()
}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.record(fmt.Sprintf(format, args...))
	r.FailNow()
}

func (r *recordingTB) Fatal(args ...any) {
	r.record(fmt.Sprint(args...))
	r.FailNow()
}

func (r *recordingTB) Skipf(string, ...any) { r.FailNow() }
func (r *recordingTB) Skip(...any)          { r.FailNow() }
func (r *recordingTB) SkipNow()             { r.FailNow() }

func (r *recordingTB) Fail() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed = true
}

func (r *recordingTB) FailNow() {
	r.Fail()
	runtime.Goexit()
}

func (r *recordingTB) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.failed
}

func (r *recordingTB) record(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, s)
}

// runRecorded runs rapid.Check against a recording TB on its own goroutine,
// because rapid ends a failing check with FailNow, which is runtime.Goexit.
func runRecorded(t *testing.T, name string, prop func(*rapid.T)) *recordingTB {
	t.Helper()

	rec := &recordingTB{name: name}
	done := make(chan struct{})
	go func() {
		defer close(done)
		rapid.Check(rec, prop)
	}()
	<-done

	return rec
}
