// Package surface_test holds the verb-surface regression checklists that
// span more than one package: the minor-warts bundle of task #98
// (TC-REG-06), the three residues of task #162, and the whitespace-only
// flag-value class of task #163 (TC-REG-30), which item (7) of the #98
// bundle opened on two flags and did not close on the rest.
//
// They live together because they share one vehicle — a scratch instance
// driven through the shipped catalog — and because each item is a statement
// about what a caller OBSERVES: an exit code, a message, a file the verb
// left behind. Asserting them from inside the packages that produce them
// would test the helper rather than the surface.
//
// Each test builds its own instance: the harness chdirs the test process, so
// these are deliberately not parallel.
package surface_test

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/test/expectfail"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// seedEpicWithStory builds the state most of these items need: an ACTIVE
// epic with one story, plus the scratch path root the artifact items use.
func seedEpicWithStory(t *testing.T) *scratch.Instance {
	t.Helper()

	inst := scratch.New(t)
	inst.Init()
	inst.Mkdir("work/scratch")
	inst.MustRun("paths", "set", "scratch", "work/scratch", "--ephemeral")
	inst.MustRun("epic", "create", "demo", "--goal", "the checklist's epic")
	inst.MustRun("epic", "activate", "demo")
	inst.MustRun("story", "add", "demo", "--title", "story one")

	return inst
}

// errorMessage reads the §6.1 error object a refusal writes to stderr.
func errorMessage(t *testing.T, stderr string) (string, string) {
	t.Helper()

	var doc struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoErrorf(t, json.Unmarshal([]byte(stderr), &doc), "stderr is not the error object: %s", stderr)

	return doc.Error.Code, doc.Error.Message
}

// TestWartsChecklist is TC-REG-06: the ten items task #98 collected from the
// two divergence audits, each one refutable on its own. Item 10 —
// `normalizeGit`'s refusal class — is asserted where the function lives
// (internal/verb), because it is unexported and its defect is the CLASS of
// the error it returns, not anything a caller sees.
func TestWartsChecklist(t *testing.T) {
	t.Run("1-story-start-self-edge-does-not-cite-the-wip-occupant", func(t *testing.T) {
		inst := seedEpicWithStory(t)
		inst.MustRun("story", "ready", "demo", "S1")
		inst.MustRun("story", "start", "demo", "S1")

		r := inst.Run("story", "start", "demo", "S1")
		require.Equal(t, 1, r.Code)
		_, msg := errorMessage(t, r.Stderr)
		assert.Contains(t, msg, "already IN-PROGRESS",
			"the self-edge must be named as such, not reported as another story holding the slot")
		assert.NotContains(t, msg, "finish or block it first",
			"the WIP-occupant advice names the story the caller just asked to start")
	})

	t.Run("2-list-status-outside-the-vocabulary-refuses", func(t *testing.T) {
		inst := scratch.New(t)
		inst.Init()

		r := inst.Run("list", "--status", "OPEN,DONE")
		require.Equal(t, 1, r.Code, "a filter matching nothing by construction is not a clean empty listing")
		code, msg := errorMessage(t, r.Stderr)
		assert.Equal(t, "usage", code)
		assert.Contains(t, msg, "OPEN,DONE")
		assert.Contains(t, msg, "NEEDS-TRIAGE", "the refusal names the closed status vocabulary")
	})

	t.Run("3-repeated-gate-skip-mark-keeps-the-first-moment", func(t *testing.T) {
		inst := scratch.New(t)
		inst.Init()
		marker := filepath.Join(inst.Dir, ".selftracked", "skip-pending")

		inst.MustRun("gate", "skip-mark")
		first, err := os.ReadFile(marker)
		require.NoError(t, err)

		second := inst.MustRun("gate", "skip-mark")
		again, err := os.ReadFile(marker)
		require.NoError(t, err)

		assert.Equal(t, string(first), string(again),
			"the pending skip's recorded moment is the FIRST skip's; a repeat must not overwrite it")
		assert.Contains(t, second.Stdout, "already",
			"the repeat says the marker was already pending instead of claiming a fresh record")
	})

	t.Run("4-archiving-an-already-archived-live-home-refuses-readably", func(t *testing.T) {
		inst := seedEpicWithStory(t)
		inst.MustRun("create", "--title", "a task with a home")
		inst.MustRun("link", "#1", "scratch:home.md", "--role", "home")

		first := inst.Run("link", "archive", "scratch:home.md")
		require.Equal(t, 1, first.Code, "the first archive of a live home needs --force")
		_, firstMsg := errorMessage(t, first.Stderr)
		assert.Contains(t, firstMsg, "re-run with --force", "the unarchived case keeps its advice")

		inst.MustRun("link", "archive", "scratch:home.md", "--force")

		// §6.2 makes --force the condition on archiving a live home, so the
		// second call is refused too — but by a message that says the
		// artifact is already archived, instead of advising a --force re-run
		// that would flip nothing.
		again := inst.Run("link", "archive", "scratch:home.md")
		require.Equal(t, 1, again.Code)
		code, msg := errorMessage(t, again.Stderr)
		assert.Equal(t, "live-home", code)
		assert.Contains(t, msg, "ALREADY archived")
		assert.NotContains(t, msg, "re-run with --force",
			"forcing a flip that has already happened changes nothing; the advice must not be repeated here")
	})

	t.Run("5-r11-advisory-claim-is-qualified", func(t *testing.T) {
		// A source check, because the defect IS the source text: r11 returns
		// (findings, error) and its error path — a base in no git repository
		// — aborts the whole verify run, which the unqualified "it never
		// fails the run" denied. Asserted by substring rather than by
		// dumping the file, so a regression reads as one line.
		body := readRepoFile(t, "internal/verify/r11.go")
		if strings.Contains(body, "it never fails\n// the run") {
			t.Error("r11's doc comment still claims the rule never fails the run; " +
				"effectiveHooksDir's error aborts it")
		}
		if !strings.Contains(body, "never sets the exit code") {
			t.Error("r11's doc comment must say what is advisory — the FINDINGS — " +
				"and name the abort path that claim does not cover")
		}
	})

	t.Run("6-load-force-announces-the-discard-only-after-the-dump-parses", func(t *testing.T) {
		inst := scratch.New(t)
		inst.Init()
		inst.WriteFile(".selftracked/dump.sql", "this is not a strk dump\n")

		r := inst.Run("load", "--force")
		require.Equal(t, 2, r.Code, "a refused dump is §8.5's exit 2")
		assert.NotContains(t, r.Stderr, "discarding ",
			"nothing was discarded: the announcement must not outlive the load that refused")
	})

	t.Run("7-whitespace-only-reason-and-resolution-are-refused", func(t *testing.T) {
		inst := seedEpicWithStory(t)
		inst.MustRun("story", "ready", "demo", "S1")

		blocked := inst.Run("story", "block", "demo", "S1", "--reason", "   ")
		require.Equal(t, 1, blocked.Code, "a blank reason records nothing and must not pass the non-empty check")
		code, _ := errorMessage(t, blocked.Stderr)
		assert.Equal(t, "usage", code)

		inst.MustRun("story", "block", "demo", "S1", "--reason", "a real reason")
		unblocked := inst.Run("story", "unblock", "demo", "S1", "--resolution", " \t ")
		require.Equal(t, 1, unblocked.Code, "a blank resolution is the §6.2 verbatim record of nothing")
	})

	t.Run("8-use-reopen-message-uses-one-reference-form", func(t *testing.T) {
		inst := scratch.New(t)
		inst.Init()
		inst.MustRun("create", "--title", "a task to close")
		inst.MustRun("set-status", "#1", "DONE", "--note", "closed")

		r := inst.Run("set-status", "#1", "OPEN")
		require.Equal(t, 1, r.Code)
		code, msg := errorMessage(t, r.Stderr)
		assert.Equal(t, "use-reopen", code)
		assert.Contains(t, msg, "strk reopen #1",
			"the command the message hands the caller uses §4's output form, as the message's first half does")
	})

	t.Run("9-overlap-warning-names-every-overlapping-root", func(t *testing.T) {
		inst := scratch.New(t)
		inst.Init()
		inst.Mkdir("work/shared")
		inst.MustRun("paths", "set", "cls@one", "work/shared")
		inst.MustRun("paths", "set", "cls@two", "work/shared")

		r := inst.MustRun("paths", "set", "cls@three", "work/shared")
		assert.Contains(t, r.Stderr, `"one"`, "the warning names the first overlapping scope")
		assert.Contains(t, r.Stderr, `"two"`,
			"an ownership ambiguity with two incumbents is two facts; reporting one hides the other")
	})
}

// TestLoadForceAnnouncesTheDiscardLast is TC-REG-48: task #186's ruling,
// landed by the amendment
// `the-discard-is-announced-only-once-nothing-can-refuse`. It is the
// build-stage half of the defect whose parse-stage half is item 6 of
// TestWartsChecklist above: the announcement used to be printed before
// `Build` ran, so a dump that parsed and then failed a §8.5 gate left
// "discarding local database: ..." standing over a database nothing had
// touched. §8.3 now states the ordering as a contract -- the summary is
// printed only after every §8.5 gate has passed, immediately before the
// atomic rename -- so no gate can refuse after the announcement.
//
// The case has two legs in one fixture because the defect is an ordering,
// and only a pair distinguishes "moved" from "deleted": without the happy
// leg a fix that simply removed the announcement would pass.
//
// It is a top-level test and not a TestWartsChecklist item: that checklist
// is bound by its own doc comment to the ten items task #98 collected, and
// #186 is not one of them.
func TestLoadForceAnnouncesTheDiscardLast(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	inst.MustRun("create", "--title", "seed task")

	dumpPath := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
	dbPath := filepath.Join(inst.Dir, ".selftracked", "db.sqlite")

	valid, err := os.ReadFile(dumpPath)
	require.NoError(t, err)

	t.Run("1-a-build-stage-refusal-is-silent-on-the-discard", func(t *testing.T) {
		// A dump that parses cleanly but trips a build-stage CHECK: the
		// tasks row's status literal leaves the column's vocabulary, and
		// the DDL block is left byte-identical so the §8.5 item-1
		// byte-equality gate is not the one that fires.
		require.NoError(t, os.WriteFile(dumpPath, []byte(bogusStatusDump(t, string(valid))), 0o600))

		before, err := os.ReadFile(dbPath)
		require.NoError(t, err)

		r := inst.Run("load", "--force")
		require.Equal(t, 2, r.Code, "a dump a build-stage gate refuses is §8.5's exit 2")
		code, _ := errorMessage(t, lastLine(r.Stderr))
		assert.Equal(t, "refused", code, "the refusal class is unchanged by the reorder")

		for _, announcement := range []string{
			"discarding ",
			"replacing an unreadable local database",
			"replacing a local database that resists inspection",
		} {
			assert.NotContains(t, r.Stderr, announcement,
				"nothing was discarded: no gate may refuse after the announcement has been made")
		}

		after, err := os.ReadFile(dbPath)
		require.NoError(t, err)
		assert.Len(t, after, len(before), "a refused load leaves the incumbent's size alone")
		assert.Equal(t, sha256.Sum256(before), sha256.Sum256(after),
			"a refused load leaves the incumbent byte-identical")
	})

	t.Run("2-a-passing-dump-still-announces-the-discard-once", func(t *testing.T) {
		require.NoError(t, os.WriteFile(dumpPath, valid, 0o600))

		r := inst.Run("load", "--force")
		require.Equal(t, 0, r.Code, "a dump every gate passes loads: %s", r.Stderr)
		assert.Equal(t, 1, strings.Count(r.Stderr, "discarding "),
			"the discard is announced exactly once")
		assert.Contains(t, r.Stderr, "discarding nothing the tracked dump lacks: every local row is in it\n",
			"a database the dump holds row for row discards nothing")
	})

	// The announcement names what only the database holds (amendment
	// `divergence-recovery-says-what-it-reverts`): a write the tracked dump
	// never saw is counted per table, not hidden in a total.
	t.Run("3-the-announcement-counts-the-unsynced-rows", func(t *testing.T) {
		inst.MustRun("create", "--title", "unsynced task")
		require.NoError(t, os.WriteFile(dumpPath, valid, 0o600))

		r := inst.Run("load", "--force")
		require.Equal(t, 0, r.Code, "a dump every gate passes loads: %s", r.Stderr)
		assert.Contains(t, r.Stderr,
			"discarding 2 local row(s) the tracked dump lacks or holds differently: tasks 1, events 1\n",
			"the unsynced task and its events row are what the load discards")
	})

	// A row both sides hold under one id, with different content, is the
	// "holds differently" half of the sentence: the local content is lost too.
	t.Run("4-the-announcement-counts-a-row-held-differently", func(t *testing.T) {
		inst.MustRun("edit", "#1", "--title", "seed task, retitled locally")
		require.NoError(t, os.WriteFile(dumpPath, valid, 0o600))

		r := inst.Run("load", "--force")
		require.Equal(t, 0, r.Code, "a dump every gate passes loads: %s", r.Stderr)
		assert.Contains(t, r.Stderr,
			"discarding 2 local row(s) the tracked dump lacks or holds differently: tasks 1, events 1\n",
			"the edited task and the edit's events row are what the load discards")
	})
}

// TestLoadForceRefusesALockedDatabase: a database another process holds
// locked is not wreckage. What the load would discard cannot be counted, so
// it is refused and the database, its unsynced task included, stays. The
// case waits out the connection's five-second busy timeout.
func TestLoadForceRefusesALockedDatabase(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	dumpPath := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
	dbPath := filepath.Join(inst.Dir, ".selftracked", "db.sqlite")
	valid, err := os.ReadFile(dumpPath)
	require.NoError(t, err)
	inst.MustRun("create", "--title", "unsynced task")
	require.NoError(t, os.WriteFile(dumpPath, valid, 0o600))
	before, err := os.ReadFile(dbPath)
	require.NoError(t, err)

	db, err := schema.Open(dbPath)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	holder, err := db.Conn(t.Context())
	require.NoError(t, err)
	defer func() { _ = holder.Close() }()
	_, err = holder.ExecContext(t.Context(), "BEGIN EXCLUSIVE")
	require.NoError(t, err)
	r := inst.Run("load", "--force")
	_, err = holder.ExecContext(t.Context(), "ROLLBACK")
	require.NoError(t, err)

	require.Equal(t, 2, r.Code, "a locked database is an environment problem: %s", r.Stderr)
	code, msg := errorMessage(t, lastLine(r.Stderr))
	assert.Equal(t, "busy", code)
	assert.Contains(t, msg, "cannot be counted")
	assert.NotContains(t, r.Stderr, "resists inspection")

	after, err := os.ReadFile(dbPath)
	require.NoError(t, err)
	assert.Equal(t, sha256.Sum256(before), sha256.Sum256(after), "the locked database was replaced")
	left, err := filepath.Glob(dbPath + ".load-*")
	require.NoError(t, err)
	assert.Empty(t, left, "a temporary database was left behind")
}

// TestLoadRefusesAFileTooLargeToBeADump: the tracked dump may arrive with a
// pull, so a file past the 256 MiB bound is refused by its size. The file is
// sparse and costs no disk.
func TestLoadRefusesAFileTooLargeToBeADump(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	const pastTheBound = 256<<20 + 1
	require.NoError(t, os.Truncate(filepath.Join(inst.Dir, ".selftracked", "dump.sql"), pastTheBound))

	r := inst.Run("load", "--force")
	require.Equal(t, 2, r.Code, "a refused dump is §8.5's exit 2")
	code, msg := errorMessage(t, lastLine(r.Stderr))
	assert.Equal(t, "refused", code)
	assert.Contains(t, msg, "larger than 256 MiB")
}

// bogusStatusDump rewrites the single `INSERT INTO tasks` statement's status
// literal to a value outside the column's CHECK vocabulary, leaving every
// other line -- the DDL block included -- byte-identical.
func bogusStatusDump(t *testing.T, text string) string {
	t.Helper()

	lines := strings.Split(text, "\n")
	edited := 0
	for i, line := range lines {
		if !strings.HasPrefix(line, "INSERT INTO tasks") {
			continue
		}
		if replaced := strings.Replace(line, "'NEEDS-TRIAGE'", "'BOGUS-STATUS'", 1); replaced != line {
			lines[i] = replaced
			edited++
		}
	}
	require.Equal(t, 1, edited, "the fixture needs exactly one tasks row to spoil")

	return strings.Join(lines, "\n")
}

// lastLine returns the final non-empty line of a stream: the §6.1 error
// object is the last thing a refusal writes, and this case's stderr may
// carry other advisory lines ahead of it.
func lastLine(stream string) string {
	lines := strings.Split(strings.TrimRight(stream, "\n"), "\n")

	return lines[len(lines)-1]
}

// TestListStatusLabelRequiresLabels is TC-REG-33: task #31's ruling, landed
// by the amendment `a-status-filter-reaches-the-rows-it-names`. `list`
// appends `AND status <> 'LABEL'` ahead of the `--status` equality test, so
// `--status LABEL` without `--labels` is unsatisfiable BY CONSTRUCTION — and
// the empty listing at exit 0 it used to return reads as "no task is in this
// status" for the one status the vocabulary refusal itself advertises.
//
// It is a top-level test and not a `TestWartsChecklist` item: that checklist
// is bound by its own doc comment to the ten items task #98 collected, and
// #31 is not one of them.
func TestListStatusLabelRequiresLabels(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	inst.MustRun("create", "--title", "a plain task")
	inst.MustRun("create", "--title", "labelmark", "--label")

	dump := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
	state := filepath.Join(inst.Dir, ".selftracked", "STATE.md")
	dumpBefore, err := os.ReadFile(dump)
	require.NoError(t, err)
	stateBefore, err := os.ReadFile(state)
	require.NoError(t, err)

	t.Run("1-the-refusal-names-both-flags", func(t *testing.T) {
		r := inst.Run("list", "--status", "LABEL")
		require.Equal(t, 1, r.Code,
			"a filter the default hide makes unsatisfiable is not a clean empty listing")
		assert.Empty(t, r.Stdout, "a refusal writes nothing on stdout")
		code, msg := errorMessage(t, r.Stderr)
		assert.Equal(t, "usage", code)
		assert.Contains(t, msg, "--status LABEL",
			"the refusal names the filter that cannot be served")
		assert.Contains(t, msg, "--labels",
			"a refusal that names neither flag is the failure mode this guard exists to prevent")
	})

	t.Run("2-the-positive-control-lists-the-marker-rows", func(t *testing.T) {
		r := inst.MustRun("list", "--status", "LABEL", "--labels")
		assert.Contains(t, r.Stdout, "labelmark",
			"--status LABEL --labels is unaffected and reaches the marker rows")
		assert.NotContains(t, r.Stdout, "a plain task",
			"the status filter still selects; --labels only drops the hide")
	})

	t.Run("3-the-negative-controls-are-unchanged", func(t *testing.T) {
		bare := inst.MustRun("list")
		assert.Contains(t, bare.Stdout, "a plain task")
		assert.NotContains(t, bare.Stdout, "labelmark", "the bare list still hides LABEL")

		wide := inst.MustRun("list", "--labels")
		assert.Contains(t, wide.Stdout, "a plain task")
		assert.Contains(t, wide.Stdout, "labelmark", "--labels widens; it does not filter")
	})

	t.Run("4-vocabulary-first-combination-second", func(t *testing.T) {
		typo := inst.Run("list", "--status", "LABELS", "--labels")
		require.Equal(t, 1, typo.Code)
		_, typoMsg := errorMessage(t, typo.Stderr)
		assert.Contains(t, typoMsg, "is not a task status",
			"a value outside the vocabulary takes the vocabulary refusal, not the combination one")
		assert.Contains(t, typoMsg, "LABEL", "the vocabulary refusal still prints the closed set")

		combo := inst.Run("list", "--status", "LABEL")
		require.Equal(t, 1, combo.Code)
		_, comboMsg := errorMessage(t, combo.Stderr)
		assert.Contains(t, comboMsg, "requires --labels",
			"a value inside the vocabulary takes the combination refusal")
		assert.NotEqual(t, typoMsg, comboMsg,
			"the ordering is what makes these two refusals rather than one")
	})

	t.Run("5-the-absent-flag-sentinel-is-untouched", func(t *testing.T) {
		r := inst.MustRun("list", "--status", "")
		assert.Contains(t, r.Stdout, "a plain task", "the empty status means no filter")
		assert.NotContains(t, r.Stdout, "labelmark", "and LABEL stays hidden with it")
	})

	t.Run("6-the-guard-precedes-the-epic-lookup", func(t *testing.T) {
		r := inst.Run("list", "--status", "LABEL", "--epic", "no-such-epic")
		require.Equal(t, 1, r.Code)
		code, msg := errorMessage(t, r.Stderr)
		assert.Equal(t, "usage", code,
			"checkLabelFilter runs before Read opens the database; checkEpicFilter runs inside it")
		assert.Contains(t, msg, "requires --labels")
		assert.NotContains(t, msg, "no-such-epic", "the epic lookup is never consulted")
	})

	t.Run("7-the-refusals-wrote-nothing", func(t *testing.T) {
		dumpAfter, err := os.ReadFile(dump)
		require.NoError(t, err)
		stateAfter, err := os.ReadFile(state)
		require.NoError(t, err)

		assert.Equal(t, string(dumpBefore), string(dumpAfter),
			"the refusal precedes Read: no events row, no dump regeneration")
		assert.Equal(t, string(stateBefore), string(stateAfter), "and no STATE.md touch")
	})
}

// TestListParkedRefusesUnparkableStatus is TC-REG-37: task #188's ruling,
// landed by the amendment
// `a-parked-filter-names-only-the-statuses-that-can-be-parked`. §5's `tasks`
// CHECK permits a non-empty `parked` only on OPEN and NEEDS-TRIAGE, so
// `--parked` beside any other `--status` builds two clauses that are
// unsatisfiable together — the filter matches nothing BY CONSTRUCTION, and
// the empty listing at exit 0 it used to return is indistinguishable from
// "no task of this status is parked", which for those two statuses is a
// real and changeable state of the backlog.
//
// It is a top-level test and not a `TestWartsChecklist` item, on the same
// reasoning `TestListStatusLabelRequiresLabels` records: the checklist is
// bound to the items task #98 collected and #188 is not one of them.
func TestListParkedRefusesUnparkableStatus(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	inst.MustRun("create", "--title", "parked open task")
	inst.MustRun("set-status", "1", "OPEN")
	inst.MustRun("park", "1", "--why", "waiting on the owner")
	inst.MustRun("create", "--title", "plain open task")
	inst.MustRun("set-status", "2", "OPEN")
	inst.MustRun("create", "--title", "parked triage task")
	inst.MustRun("park", "3", "--why", "waiting on a dependency")
	inst.MustRun("create", "--title", "plain triage task")

	t.Run("1-the-positive-controls-list-the-parked-rows", func(t *testing.T) {
		open := inst.MustRun("list", "--status", "OPEN", "--parked")
		assert.Contains(t, open.Stdout, "parked open task",
			"--status OPEN --parked is a legal combination and lists the parked OPEN rows")
		assert.NotContains(t, open.Stdout, "plain open task",
			"--parked still restricts; without this the suite cannot tell this "+
				"change from one that broke --parked outright")

		triage := inst.MustRun("list", "--status", "NEEDS-TRIAGE", "--parked")
		assert.Contains(t, triage.Stdout, "parked triage task",
			"NEEDS-TRIAGE is the CHECK's other allowed status")
		assert.NotContains(t, triage.Stdout, "plain triage task")
	})

	t.Run("2-bare-parked-is-untouched", func(t *testing.T) {
		r := inst.MustRun("list", "--parked")
		assert.Contains(t, r.Stdout, "parked open task")
		assert.Contains(t, r.Stdout, "parked triage task",
			"--parked with no --status lists every parked task, across both statuses")
		assert.NotContains(t, r.Stdout, "plain open task")
		assert.NotContains(t, r.Stdout, "plain triage task")
	})

	t.Run("3-the-sentinel-is-untouched", func(t *testing.T) {
		r := inst.MustRun("list", "--status", "", "--parked")
		assert.Contains(t, r.Stdout, "parked open task",
			"the empty status is §6.1's absent-flag sentinel: bare --parked, not the empty status")
		assert.Contains(t, r.Stdout, "parked triage task")
		assert.NotContains(t, r.Stdout, "plain open task")
	})

	// The empty-but-legal control needs a tracker with NO parked
	// NEEDS-TRIAGE task, so the parked one is released here — the last write
	// this test makes, and the baseline every refusal below is measured
	// against.
	inst.MustRun("unpark", "3")

	dump := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
	state := filepath.Join(inst.Dir, ".selftracked", "STATE.md")
	dumpBefore, err := os.ReadFile(dump)
	require.NoError(t, err)
	stateBefore, err := os.ReadFile(state)
	require.NoError(t, err)

	t.Run("4-a-legal-combination-that-matches-nothing-stays-an-answer", func(t *testing.T) {
		r := inst.MustRun("list", "--status", "NEEDS-TRIAGE", "--parked")
		assert.NotContains(t, r.Stdout, "parked triage task")
		assert.NotContains(t, r.Stdout, "plain triage task")
		assert.Equal(t, 0, r.Code,
			"no NEEDS-TRIAGE task happens to be parked — a real state of the backlog, "+
				"not a combination the schema forbids")
	})

	t.Run("5-the-refusal-names-the-flag-and-the-domain", func(t *testing.T) {
		for _, args := range [][]string{
			{"list", "--status", "DONE", "--parked"},
			{"list", "--status", "DONE", "--parked", "--json"},
		} {
			r := inst.Run(args...)
			require.Equalf(t, 1, r.Code, "%v: a filter the CHECK makes unsatisfiable "+
				"is not a clean empty listing", args)
			assert.Emptyf(t, r.Stdout, "%v: a refusal writes nothing on stdout", args)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equal(t, "usage", code)
			assert.Contains(t, msg, "--parked",
				"a refusal that names neither the flag nor the domain is the failure "+
					"mode this guard exists to prevent")
			assert.Contains(t, msg, "DONE", "the message echoes the status the caller typed")
			assert.Contains(t, msg, "OPEN")
			assert.Contains(t, msg, "NEEDS-TRIAGE")
		}
	})

	t.Run("6-the-whole-refused-set-not-one-member", func(t *testing.T) {
		for _, status := range []string{"IN-REVIEW", "DONE", "WONT-DO", "DUPLICATE"} {
			r := inst.Run("list", "--status", status, "--parked")
			require.Equalf(t, 1, r.Code, "%s with --parked matches nothing by construction", status)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equal(t, "usage", code)
			assert.Contains(t, msg, status,
				"one case per status, so a predicate that lost a clause is a failure "+
					"and not a silent narrowing")
		}

		label := inst.Run("list", "--status", "LABEL", "--labels", "--parked")
		require.Equal(t, 1, label.Code, "LABEL is not in the CHECK's allow-list either")
		_, msg := errorMessage(t, label.Stderr)
		assert.Contains(t, msg, "cannot be combined with --parked")
	})

	t.Run("7-vocabulary-first-label-second-parked-third", func(t *testing.T) {
		typo := inst.Run("list", "--status", "LABELS", "--parked")
		require.Equal(t, 1, typo.Code)
		_, typoMsg := errorMessage(t, typo.Stderr)
		assert.Contains(t, typoMsg, "is not a task status",
			"a value outside the vocabulary takes the vocabulary refusal")

		label := inst.Run("list", "--status", "LABEL", "--parked")
		require.Equal(t, 1, label.Code)
		_, labelMsg := errorMessage(t, label.Stderr)
		assert.Contains(t, labelMsg, "requires --labels",
			"without --labels the LABEL refusal still stands first; the existing "+
				"order is deliberately left alone")

		parked := inst.Run("list", "--status", "LABEL", "--labels", "--parked")
		require.Equal(t, 1, parked.Code)
		_, parkedMsg := errorMessage(t, parked.Stderr)
		assert.Contains(t, parkedMsg, "cannot be combined with --parked")

		assert.NotEqual(t, typoMsg, labelMsg, "the ordering is what makes these three")
		assert.NotEqual(t, labelMsg, parkedMsg, "refusals rather than one")
	})

	t.Run("8-the-guard-precedes-the-epic-lookup", func(t *testing.T) {
		r := inst.Run("list", "--status", "DONE", "--parked", "--epic", "no-such-epic")
		require.Equal(t, 1, r.Code)
		code, msg := errorMessage(t, r.Stderr)
		assert.Equal(t, "usage", code,
			"checkParkedFilter runs before Read opens the database; checkEpicFilter runs inside it")
		assert.Contains(t, msg, "cannot be combined with --parked")
		assert.NotContains(t, msg, "no-such-epic", "the epic lookup is never consulted")
	})

	t.Run("9-the-refusals-wrote-nothing", func(t *testing.T) {
		dumpAfter, err := os.ReadFile(dump)
		require.NoError(t, err)
		stateAfter, err := os.ReadFile(state)
		require.NoError(t, err)

		assert.Equal(t, string(dumpBefore), string(dumpAfter),
			"the refusal precedes Read: no events row, no dump regeneration")
		assert.Equal(t, string(stateBefore), string(stateAfter), "and no STATE.md touch")
	})
}

// TestEditRefusesCrossDomainFlags is residue (1) of task #162: the task
// branch refuses a flag belonging to another ref kind, and the story and
// epic branches must refuse theirs the same way rather than accept and drop
// it — the silent-drop defect the amendment behind #95 removed for
// `--title` alone.
func TestEditRefusesCrossDomainFlags(t *testing.T) {
	inst := seedEpicWithStory(t)

	t.Run("story-branch-refuses-task-and-epic-flags", func(t *testing.T) {
		for _, flag := range [][]string{
			{"--goal", "a goal"},
			{"--note", "a note"},
			{"--epic", "other"},
			{"--detach"},
			// `--story` is a task flag (amendment `tasks-carry-their-story`);
			// `--consumes`/`--produces` lost their columns in schema v3
			// (amendment `stories-link-their-artifacts`).
			{"--story", "S1"},
			{"--consumes", "input"},
			{"--produces", "output"},
		} {
			args := append([]string{"edit", "epic:demo/S1", "--dod", "a dod"}, flag...)
			r := inst.Run(args...)
			require.Equalf(t, 1, r.Code, "%v: a flag a story has no field for must refuse, not be dropped", args)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equal(t, "usage", code)
			assert.Contains(t, msg,
				"--goal/--note/--append-note/--epic/--detach/--story/--consumes/--produces do not apply to a story",
				"the message names the kind's whole foreign set, not the one flag supplied")
		}
	})

	t.Run("epic-branch-refuses-everything-but-goal", func(t *testing.T) {
		for _, flag := range [][]string{
			{"--title", "a title"},
			{"--note", "a note"},
			{"--dod", "a dod"},
			{"--consumes", "input"},
			{"--produces", "output"},
			{"--epic", "other"},
			{"--detach"},
			{"--story", "S1"},
		} {
			args := append([]string{"edit", "epic:demo", "--goal", "a new goal"}, flag...)
			r := inst.Run(args...)
			require.Equalf(t, 1, r.Code, "%v: an epic takes --goal and nothing else", args)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equal(t, "usage", code)
			assert.Contains(t, msg,
				"--title/--note/--append-note/--dod/--consumes/--produces/--epic/--detach/--story do not apply to an epic",
				"the message names the kind's whole foreign set, not the one flag supplied")
		}
	})

	// The third branch, added by the amendment
	// `each-edit-branch-refuses-the-flags-it-does-not-read`: a task
	// reference takes --title/--note/--epic/--detach, so the story and epic
	// flags are its foreign set. The screening lands ahead of the branch's
	// own presence check and ahead of every write, so each foreign flag is
	// given alone and nothing is written.
	t.Run("task-branch-refuses-story-and-epic-flags", func(t *testing.T) {
		inst.MustRun("create", "--title", "a task the foreign flags are aimed at")

		dump := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
		state := filepath.Join(inst.Dir, ".selftracked", "STATE.md")
		dumpBefore, err := os.ReadFile(dump)
		require.NoError(t, err)
		stateBefore, err := os.ReadFile(state)
		require.NoError(t, err)

		for _, flag := range [][]string{
			{"--goal", "a goal"},
			{"--dod", "a dod"},
			{"--consumes", "input"},
			{"--produces", "output"},
		} {
			args := append([]string{"edit", "#1"}, flag...)
			r := inst.Run(args...)
			require.Equalf(t, 1, r.Code, "%v: a task takes --title/--note/--epic/--detach and nothing else", args)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equal(t, "usage", code)
			assert.Contains(t, msg, "--goal/--dod/--consumes/--produces do not apply to a task",
				"the message names the kind's whole foreign set, not the one flag supplied")
		}

		dumpAfter, err := os.ReadFile(dump)
		require.NoError(t, err)
		stateAfter, err := os.ReadFile(state)
		require.NoError(t, err)
		assert.Equal(t, string(dumpBefore), string(dumpAfter),
			"the refusal precedes every write: no events row, no dump regeneration")
		assert.Equal(t, string(stateBefore), string(stateAfter), "and no STATE.md touch")
	})
}

// TestStoryShowJSONCarriesAnEpisodeArray is residue (3) of task #162: a
// story with no episodes must marshal `episodes: []`, the §6.1 posture every
// other listing on this surface already keeps, not `null`.
func TestStoryShowJSONCarriesAnEpisodeArray(t *testing.T) {
	inst := seedEpicWithStory(t)

	r := inst.MustRun("show", "epic:demo/S1", "--json")
	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(r.Stdout), &doc))
	require.Contains(t, doc, "episodes")
	assert.JSONEq(t, "[]", string(doc["episodes"]),
		"an empty section is an empty array; null makes every consumer special-case the empty case")
}

// TestWhitespaceOnlyFreeTextFlagsRefused is TC-REG-30: task #163, the class
// TC-REG-06's item (7) opened and did not close. Item (7) screened `--reason`
// and `--resolution`; every other free-text flag whose door tested its value
// by a bare `== ""` still admitted a value non-empty by `len()` and empty in
// meaning — a title of three spaces, a `--why` of a tab.
//
// The cases are driven as one table because the contract is a CLASS, not a
// per-verb wart: a free-text flag value carrying no text is refused at exit 1,
// wherever the door stands. The refusal CODE is per case — `usage` at the flag
// doors, `constraint` at `set-status --note`, whose gate composes the class the
// schema CHECK behind it would abort with (§6.1) — and each case also pins a
// substring of the message its own refusal site emits, because a look-alike
// check downstream can answer with the same code and exit status and leave the
// case green after the door it means to pin was deleted: `story done
// --commits` would otherwise pass on `checkCommitsShape` alone. Every case here
// is a refusal, so the seeded state survives the whole table and the subtests
// are order-free.
//
// The table carries a SECOND class as of task #172 (amendment
// `a-given-flag-carries-text`, TC-REG-34): the doors that tested emptiness
// NOT AT ALL, which #163's `== ""` sweep could not see because there was no
// spelling to sweep — `create --note`, `worklog add --note`/`--gate`/
// `--review`, `story done --review`, `paths set --note`, `rel add --note`,
// and `set-status --note` on a NON-closing transition. They are `usage` like
// the first class, and their message is its own shape — `<door> <flag> was
// given but carries no text; omit the flag instead` — because these flags
// are OPTIONAL and a refusal calling an optional flag required is a wrong
// sentence in the caller's terms. Omission stays admitted at every one of
// them; `TestGivenFlagCarriesText` below holds that half.
//
// Two doors are deliberately absent, and their absence is the item's bound.
// `config set production_globs '   '` stays ACCEPTED — an empty or
// whitespace-only value is the spec's sanctioned opt-out from the untraced-
// production warning (§6.2's `config` row) — and it is asserted here so the
// predicate cannot be carried to it by a later sweep, the second class
// included. Positional operands are out of scope with it, and so is
// `worklog add --commits`, whose own three-form gate answers first and is
// asserted below with its own message.
func TestWhitespaceOnlyFreeTextFlagsRefused(t *testing.T) {
	inst := seedEpicWithStory(t)
	inst.MustRun("epic", "create", "second", "--goal", "the epic the dissolve case names")
	inst.MustRun("criteria", "add", "demo", "--text", "an owner-attested criterion")
	inst.MustRun("story", "ready", "demo", "S1")
	inst.MustRun("story", "start", "demo", "S1")
	inst.MustRun("create", "--title", "a live task")
	inst.MustRun("create", "--title", "a task to close")
	inst.MustRun("set-status", "#2", "DONE", "--note", "closed for the reopen case")
	inst.MustRun("create", "--title", "a task awaiting a verdict")
	inst.MustRun("set-status", "#3", "IN-REVIEW", "--note", "under review")

	for _, c := range []struct {
		name string
		argv []string
		code string
		msg  string
	}{
		{
			"create --title",
			[]string{"create", "--title", "   "},
			"usage", "create requires --title carrying text",
		},
		{
			"epic create --goal",
			[]string{"epic", "create", "third", "--goal", "  "},
			"usage", "epic create requires --goal carrying text",
		},
		{
			"epic pause --why",
			[]string{"epic", "pause", "demo", "--why", "  "},
			"usage", "epic pause requires --why carrying text",
		},
		{
			"epic dissolve --why",
			[]string{"epic", "dissolve", "second", "--why", "   "},
			"usage", "epic dissolve requires --why carrying text",
		},
		{
			"story add --title",
			[]string{"story", "add", "demo", "--title", "  "},
			"usage", "story add requires --title carrying text",
		},
		{
			"story block --reason",
			[]string{"story", "block", "demo", "S1", "--reason", "   "},
			"usage", "story block requires --reason carrying text",
		},
		{"story done --gate", []string{
			"story", "done", "demo", "S1", "--commits", "legacy: none", "--gate", "  ",
		}, "usage", "story done requires --commits and --gate carrying text"},
		{"story done --commits", []string{
			"story", "done", "demo", "S1", "--commits", "   ", "--gate", "go test ./...",
		}, "usage", "story done requires --commits and --gate carrying text"},
		{
			"story dissolve --why",
			[]string{"story", "dissolve", "demo", "S1", "--why", "  "},
			"usage", "story dissolve requires --why carrying text",
		},
		{
			"reopen --why",
			[]string{"reopen", "#2", "--why", "  "},
			"usage", "reopen requires --why carrying text",
		},
		{
			"park --why",
			[]string{"park", "#1", "--why", "   "},
			"usage", "park requires --why carrying text",
		},
		{
			"set-status --note",
			[]string{"set-status", "#1", "DONE", "--note", "   "},
			"constraint", "needs a closing note",
		},
		{
			"criteria add --text",
			[]string{"criteria", "add", "demo", "--text", "  "},
			"usage", "criteria add requires --text carrying text",
		},
		{
			"criteria add --criterion",
			[]string{"criteria", "add", "demo", "--criterion", "  "},
			"usage", "criteria add requires --text carrying text",
		},
		{
			"criteria met --evidence",
			[]string{"criteria", "met", "demo", "1", "--evidence", "   "},
			"usage", "criteria met requires --evidence carrying text",
		},
		{
			"criteria edit --text",
			[]string{"criteria", "edit", "demo", "1", "--text", "  "},
			"usage", "criteria edit requires --text carrying text",
		},
		{
			"criteria edit --criterion",
			[]string{"criteria", "edit", "demo", "1", "--criterion", "  "},
			"usage", "criteria edit requires --text carrying text",
		},
		{
			"edit --title",
			[]string{"edit", "#1", "--title", "  "},
			"usage", "--title carries no text",
		},
		{
			"edit --note",
			[]string{"edit", "#1", "--note", "   "},
			"usage", "--note carries no text",
		},
		{
			"edit --goal",
			[]string{"edit", "epic:demo", "--goal", "  "},
			"usage", "--goal carries no text",
		},
		{
			"edit --dod",
			[]string{"edit", "epic:demo/S1", "--dod", "  "},
			"usage", "--dod carries no text",
		},
		// The second class (#172): doors that tested emptiness not at all.
		{
			"create --note",
			[]string{"create", "--title", "a title that carries text", "--note", "   "},
			"usage", "create --note was given but carries no text; omit the flag instead",
		},
		{
			"set-status --note on the IN-REVIEW exit",
			[]string{"set-status", "#3", "OPEN", "--note", "   "},
			"usage", "set-status --note was given but carries no text; omit the flag instead",
		},
		{"worklog add --note", []string{
			"worklog", "add", "demo", "--story", "S1", "--state", "DONE", "--corrects", "2",
			"--note", "  ",
		}, "usage", "worklog add --note was given but carries no text; omit the flag instead"},
		{"worklog add --gate", []string{
			"worklog", "add", "demo", "--story", "S1", "--state", "DONE", "--corrects", "2",
			"--gate", "  ",
		}, "usage", "worklog add --gate was given but carries no text; omit the flag instead"},
		{"worklog add --review", []string{
			"worklog", "add", "demo", "--story", "S1", "--state", "DONE", "--corrects", "2",
			"--review", "   ",
		}, "usage", "worklog add --review was given but carries no text; omit the flag instead"},
		{"story done --review", []string{
			"story", "done", "demo", "S1", "--commits", "legacy: none",
			"--gate", "go test ./...", "--review", "  ",
		}, "usage", "story done --review was given but carries no text; omit the flag instead"},
		{
			"paths set --note",
			[]string{"paths", "set", "code", "work/scratch", "--note", "  "},
			"usage", "paths set --note was given but carries no text; omit the flag instead",
		},
		{
			"rel add --note",
			[]string{"rel", "add", "#1", "relates", "#2", "--note", "   "},
			"usage", "rel add --note was given but carries no text; omit the flag instead",
		},
		// The bound the second class must NOT swallow: `--commits` keeps
		// `checkCommitsShape`'s own message naming the three forms, so a
		// later tidy-up cannot collapse the two gates into one.
		{"worklog add --commits keeps its own gate", []string{
			"worklog", "add", "demo", "--story", "S1", "--state", "DONE", "--corrects", "2",
			"--commits", "   ",
		}, "usage", "matches none of the three forms"},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := trackedPair(t, inst)
			r := inst.Run(c.argv...)
			require.Equalf(t, 1, r.Code,
				"%v: a value that is whitespace only records nothing and must be refused, "+
					"not stored; stderr %s stdout %s", c.argv, r.Stderr, r.Stdout)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equal(t, c.code, code, "the refusal class this door's own site returns (§6.1)")
			assert.Containsf(t, msg, c.msg,
				"%v: the refusal must come from the flag's own door; a look-alike check "+
					"downstream returns the same code and exit status and would leave this "+
					"case green after the door was deleted", c.argv)
			assert.Equalf(t, before, trackedPair(t, inst),
				"%v: the refusal must write nothing; a tracked pair that moved is a screen "+
					"placed AFTER the write rather than before it", c.argv)
		})
	}

	t.Run("config-set-production-globs-keeps-its-sanctioned-opt-out", func(_ *testing.T) {
		inst.MustRun("config", "set", "production_globs", "   ")
	})
}

// trackedPair reads the two files a write regenerates, so a refusal can be
// asserted to have moved neither.
func trackedPair(t *testing.T, inst *scratch.Instance) [2]string {
	t.Helper()

	dump, err := os.ReadFile(filepath.Join(inst.Dir, ".selftracked", "dump.sql"))
	require.NoError(t, err)
	state, err := os.ReadFile(filepath.Join(inst.Dir, ".selftracked", "STATE.md"))
	require.NoError(t, err)

	return [2]string{string(dump), string(state)}
}

// TestGivenFlagCarriesText is TC-REG-34: task #172 and the amendment
// `a-given-flag-carries-text`. `TestWhitespaceOnlyFreeTextFlagsRefused`
// above holds the refusals; this test holds the half that keeps the change
// from turning seven OPTIONAL flags into required ones, plus the two
// mechanical fixes that ride with it.
//
// Each door is walked three ways — the flag omitted, the flag carrying real
// text, and the flag given as the explicit empty string, which §6.1 fixes as
// the absent-flag sentinel and this amendment does not touch. All three
// succeed, and the value that carried text is stored VERBATIM: `blankText`
// decides admission, it never edits.
//
// The ordering assertion at `set-status` is here rather than in the refusal
// table because it is about which of two gates answers, not about the class:
// a DONE close keeps `requireClosingNote`'s `constraint`, and the new screen
// must never overtake it.
func TestGivenFlagCarriesText(t *testing.T) {
	inst := seedEpicWithStory(t)
	inst.MustRun("criteria", "add", "demo", "--text", "an owner-attested criterion")
	inst.MustRun("story", "ready", "demo", "S1")
	inst.MustRun("story", "start", "demo", "S1")

	t.Run("omitted-and-explicitly-empty-flags-stay-optional", func(t *testing.T) {
		inst.MustRun("create", "--title", "no note at all")              // #1
		inst.MustRun("create", "--title", "an empty note", "--note", "") // #2
		inst.MustRun("create", "--title", "a real note", "--note", "  a reason with padding  ")

		r := inst.MustRun("show", "#3", "--json")
		assert.Contains(t, r.Stdout, `"note":"  a reason with padding  "`,
			"a value that carries text is stored verbatim, padding included")

		inst.MustRun("paths", "set", "code", "work/scratch")
		inst.MustRun("paths", "set", "docs", "work/scratch", "--note", "")
		inst.MustRun("paths", "set", "test", "work/scratch", "--note", "a real note")

		inst.MustRun("rel", "add", "#1", "relates", "#2")
		inst.MustRun("rel", "add", "#1", "depends", "#3", "--note", "")

		inst.MustRun("worklog", "add", "demo", "--story", "S1", "--state", "IN-PROGRESS",
			"--corrects", "1")
		inst.MustRun("worklog", "add", "demo", "--story", "S1", "--state", "IN-PROGRESS",
			"--corrects", "1", "--note", "", "--gate", "", "--review", "")
		inst.MustRun("worklog", "add", "demo", "--story", "S1", "--state", "IN-PROGRESS",
			"--corrects", "1", "--note", "a note", "--gate", "a gate", "--review", "a review")
	})

	t.Run("rel-add-without-a-note-leaves-no-dangling-separator", func(t *testing.T) {
		r := inst.MustRun("log", "#1")
		assert.NotContains(t, r.Stdout, "add relates #2: ",
			"a note-less rel add must not render a separator introducing nothing")
		assert.Contains(t, r.Stdout, "add relates #2",
			"and the detail itself must still be there")
		assert.NotContains(t, r.Stdout, "add depends #3: ",
			"the explicit empty string is the absent-flag sentinel and renders the same way")
	})

	t.Run("rel-add-with-a-note-still-renders-it", func(t *testing.T) {
		inst.MustRun("create", "--title", "a fourth task")
		inst.MustRun("rel", "add", "#1", "supersedes", "#4", "--note", "a reason")
		r := inst.MustRun("log", "#1")
		assert.Contains(t, r.Stdout, "add supersedes #4: a reason")
	})

	t.Run("set-status-closing-transitions-keep-their-own-gate", func(t *testing.T) {
		for _, target := range []string{"DONE", "WONT-DO"} {
			r := inst.Run("set-status", "#1", target, "--note", "   ")
			require.Equalf(t, 1, r.Code, "%s with a blank note must be refused", target)
			code, msg := errorMessage(t, r.Stderr)
			assert.Equalf(t, "constraint", code,
				"`requireClosingNote` runs FIRST, so %s keeps the class TC-REG-30 asserts; "+
					"a `usage` here means the new screen overtook it", target)
			assert.Contains(t, msg, "needs a closing note")
		}
	})

	t.Run("set-status-out-of-in-review-with-no-note-stays-the-triggers", func(t *testing.T) {
		inst.MustRun("set-status", "#2", "IN-REVIEW", "--note", "awaiting a verdict")
		r := inst.Run("set-status", "#2", "OPEN")
		require.Equal(t, 1, r.Code, "the absent-flag case is still the trigger's")
		code, msg := errorMessage(t, r.Stderr)
		assert.Equal(t, "constraint", code,
			"an OMITTED --note never reaches the new screen; the trigger answers it")
		assert.Contains(t, msg, "leaving IN-REVIEW requires the owner verdict in --note")
	})

	t.Run("set-status-out-of-in-review-with-real-text-is-admitted", func(t *testing.T) {
		inst.MustRun("set-status", "#2", "OPEN", "--note", "the owner ratified it")
		r := inst.MustRun("show", "#2", "--json")
		assert.Contains(t, r.Stdout, `"note":"the owner ratified it"`)
	})

	t.Run("story-done-with-a-real-review-is-admitted", func(_ *testing.T) {
		inst.MustRun("story", "done", "demo", "S1",
			"--commits", "legacy: none", "--gate", "go test ./...", "--review", "a real review")
	})
}

// readRepoFile reads a tracked source file by repository-relative path, for
// the two checklist items whose subject is the source text itself.
func readRepoFile(t *testing.T, rel string) string {
	t.Helper()

	body, err := os.ReadFile(filepath.Join(expectfail.RepoRoot(), filepath.FromSlash(rel)))
	require.NoError(t, err)

	return string(body)
}
