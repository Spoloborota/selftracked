package verb

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/approval"
	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// The approval gate of condition (3)'s engine (§6.2, amendment
// `runnable-criteria-run-only-when-approved-here`), white-box: the record
// is a stub here, so what is pinned is the engine's answer to it — what
// executes, what is recorded, what the two callers get back. The record
// itself, git and the verb surface are the txtar fixtures' and
// internal/approval's.

// The two failures the stubs below hand the engine: a git that could not
// run (any non-record error rides out as the engine's error) and a check
// that must never be called.
var (
	errGitDown    = errors.New("git is not on PATH")
	errNotReached = errors.New("must not be reached")
)

// approveOnly is an approvalCheck that approves exactly the given texts.
func approveOnly(texts ...string) approvalCheck {
	return func(context.Context) (func(string) bool, error) {
		return func(text string) bool { return slices.Contains(texts, text) }, nil
	}
}

// seedGateEpic seats, on the fixture epic, two runnable criteria and one
// unmet owner-attested criterion. The runnable commands write marker files
// that would be detectable — the test asserts on the rows instead, which is
// what "records nothing" is about.
func seedGateEpic(t *testing.T) *sql.DB {
	t.Helper()
	db := freshEpicDB(t)
	execSeed(t, db, `INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES ('e', 1, '$ true', 0)`)
	execSeed(t, db, `INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES ('e', 2, '$ false', 0)`)
	execSeed(t, db, `INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES ('e', 3, 'the owner agrees', 0)`)
	return db
}

func gateRun(t *testing.T, db *sql.DB, approved approvalCheck) criteriaRun {
	t.Helper()
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	run, err := runCriteria(t.Context(), tx, fixtureEpic, true, approved)
	if err != nil {
		t.Fatalf("runCriteria: %v", err)
	}
	// The rows are read through the SAME transaction, so a write the engine
	// made is visible here before the rollback.
	rows, err := tx.QueryContext(t.Context(),
		`SELECT seq, evidence FROM epic_criteria WHERE epic = 'e' AND criterion GLOB '$ *' ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var seq int64
		var evidence string
		if err := rows.Scan(&seq, &evidence); err != nil {
			t.Fatal(err)
		}
		if executed := len(run.output) > 0; (evidence != "") != executed {
			t.Errorf("criterion %d evidence %q, executed=%v: the run recorded what it did not execute, or the reverse",
				seq, evidence, executed)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return run
}

// TestGateRefusesAllOrNothing: one unapproved runnable stops EVERY runnable,
// the approved one included, nothing is recorded, the unapproved seqs come
// back in order, and the attested half is still walked.
func TestGateRefusesAllOrNothing(t *testing.T) {
	t.Parallel()
	db := seedGateEpic(t)
	run := gateRun(t, db, approveOnly("$ true"))
	if !slices.Equal(run.unapproved, []int64{2}) {
		t.Fatalf("unapproved = %v, want [2]", run.unapproved)
	}
	if len(run.output) != 0 || len(run.failedRuns) != 0 || run.counts.executed != 0 {
		t.Fatalf("something executed: output %v, failed %v, counts %+v", run.output, run.failedRuns, run.counts)
	}
	if !slices.Contains(run.attested, "(3) criterion 3 is owner-attested and not met") {
		t.Fatalf("the attested half was not walked: %v", run.attested)
	}
	if run.counts.attested != 1 {
		t.Fatalf("attested count %d, want 1", run.counts.attested)
	}
}

// TestGateLetsApprovedRunnablesRun: with every text approved the engine
// runs as it did before the amendment — in seq order, stop at first
// failure.
func TestGateLetsApprovedRunnablesRun(t *testing.T) {
	t.Parallel()
	db := seedGateEpic(t)
	run := gateRun(t, db, approveOnly("$ true", "$ false"))
	if len(run.unapproved) != 0 || run.recordErr != nil {
		t.Fatalf("gate did not pass: unapproved %v, record %v", run.unapproved, run.recordErr)
	}
	if run.counts.executed != 2 || run.counts.passed != 1 || len(run.failedRuns) != 1 {
		t.Fatalf("counts %+v, failed %v", run.counts, run.failedRuns)
	}
}

// TestGateCarriesARecordErrorAndRunsNothing: a record that cannot be read
// rides in the result for the caller to class, no command runs, and the
// attested half is still walked; any other error from the check is the
// engine's error.
func TestGateCarriesARecordErrorAndRunsNothing(t *testing.T) {
	t.Parallel()
	db := seedGateEpic(t)
	rerr := &approval.RecordError{Path: "x", Cause: "the approval record x is a symbolic link"}
	run := gateRun(t, db, func(context.Context) (func(string) bool, error) { return nil, rerr })
	if !errors.Is(run.recordErr, rerr) || len(run.output) != 0 {
		t.Fatalf("recordErr %v, output %v", run.recordErr, run.output)
	}
	if len(run.attested) != 1 {
		t.Fatalf("the attested half was not walked: %v", run.attested)
	}

	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	_, err = runCriteria(t.Context(), tx, fixtureEpic, true,
		func(context.Context) (func(string) bool, error) { return nil, errGitDown })
	if !errors.Is(err, errGitDown) {
		t.Fatalf("err = %v, want the git failure itself", err)
	}
}

// TestGateIsNotConsultedWithoutARunnable: an epic of owner-attested
// criteria never asks the record — the check function must not be called.
func TestGateIsNotConsultedWithoutARunnable(t *testing.T) {
	t.Parallel()
	db := freshEpicDB(t)
	execSeed(t, db,
		`INSERT INTO epic_criteria (epic, seq, criterion, met, evidence) VALUES ('e', 1, 'the owner agrees', 1, 'signed')`)
	called := false
	run := gateRun(t, db, func(context.Context) (func(string) bool, error) {
		called = true
		return nil, errNotReached
	})
	if called {
		t.Fatal("the record was consulted for an epic with no runnable criterion")
	}
	if run.counts.attested != 1 || len(run.attested) != 0 {
		t.Fatalf("counts %+v, attested %v", run.counts, run.attested)
	}
}

// TestCloseListsTheUnapprovedBesideTheOtherBlockers: in a close, an
// unapproved criterion and a record cause are LINES of the complete list,
// and the attested blocker stands beside them.
func TestCloseListsTheUnapprovedBesideTheOtherBlockers(t *testing.T) {
	t.Parallel()
	db := seedGateEpic(t)
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	blockers, _, err := closeBlockers(t.Context(), tx, fixtureEpic, approveOnly("$ true"))
	if err != nil {
		t.Fatal(err)
	}
	assertBlocker(t, blockers, "(3) criterion 2 is not approved on this machine: strk criteria approve e 2 --text T")
	assertBlocker(t, blockers, "(3) criterion 3 is owner-attested and not met")
	for _, b := range blockers {
		if b == "(3) criterion 2 failed: false" {
			t.Fatalf("criterion 2 executed under an unapproved gate: %v", blockers)
		}
	}

	rerr := &approval.RecordError{Path: "x", Cause: "the approval record x is not a regular file"}
	blockers, _, err = closeBlockers(t.Context(), tx, fixtureEpic,
		func(context.Context) (func(string) bool, error) { return nil, rerr })
	if err != nil {
		t.Fatal(err)
	}
	assertBlocker(t, blockers, "(3) the approval record cannot be read: the approval record x is not a regular file")
	assertBlocker(t, blockers, "(3) criterion 3 is owner-attested and not met")
}

// TestALoadedControlByteTextIsApprovableByNoArgv (§6.2): a runnable text
// holding a C0 byte reaches the table only past the text doors (`load`,
// `import`, raw SQL — seeded raw here). Typing it exactly is refused by
// §8.1's door before the comparison; typing anything else is `mismatch`; so
// no argv approves it, and the row stays unapproved: `check` refuses
// `unapproved`, and `criteria edit` is the door.
func TestALoadedControlByteTextIsApprovableByNoArgv(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	// Seeded raw before the first verb writes a dump, so the tracker is not
	// diverged when the verbs run — the state `load` of such a dump leaves.
	const planted = "$ true #\x01"
	db, err := schema.OpenWrite(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('c0', 'a loaded criterion', 'ACTIVE', '2026-10-04')`,
		`INSERT INTO epic_criteria (epic, seq, criterion, met) VALUES ('c0', 1, '` + planted + `', 0)`,
	} {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()

	code, token, _ := runVerbRefused(t, verbCriteria, subApprove, "c0", "1", "--text", planted)
	if code != 1 || token != codeControlChars {
		t.Fatalf("the exact bytes: exit %d code %q, want 1 %q", code, token, codeControlChars)
	}
	for _, typed := range []string{"$ true #", "$ true #\uFFFD", "$ true #\\x01"} {
		code, token, msg := runVerbRefused(t, verbCriteria, subApprove, "c0", "1", "--text", typed)
		if code != 1 || token != codeMismatch {
			t.Fatalf("%q: exit %d code %q, want 1 %q", typed, code, token, codeMismatch)
		}
		if strings.Contains(msg, "true #") {
			t.Fatalf("the mismatch refusal echoes the stored text: %s", msg)
		}
	}
	code, token, _ = runVerbRefused(t, verbCriteria, "check", "c0")
	if code != 1 || token != codeUnapproved {
		t.Fatalf("check: exit %d code %q, want 1 %q", code, token, codeUnapproved)
	}
	path, err := approval.Locate(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	set, err := approval.Read(path)
	if err != nil || len(set) != 0 {
		t.Fatalf("record %v, err %v: an approval was written for a text no door accepts", set, err)
	}
}

// TestGateApproveStoredReportsAnAppendFailure (§6.2): when the row has
// committed and its record line cannot be written, the door says so in one
// stderr line naming the repair, `criteria approve`, and prints nothing to
// stdout — the exit stays the door's 0. The handle is closed before the
// append, so the append fails.
func TestGateApproveStoredReportsAnAppendFailure(t *testing.T) {
	t.Parallel()
	app, err := approval.OpenAppend(filepath.Join(t.TempDir(), approval.Dir, approval.File))
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	approveStored(&cli.Env{Stdout: &stdout, Stderr: &stderr}, app, "e", 3, "$ true")
	got := stderr.String()
	for _, want := range []string{
		"criterion 3 on epic:e is stored but not approved on this machine",
		"approve it with `strk criteria approve e 3 --text T`",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("stderr %q does not say %q", got, want)
		}
	}
	if strings.Count(got, "\n") != 1 || !strings.HasSuffix(got, "\n") {
		t.Errorf("stderr %q is not one line", got)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout %q, want nothing", stdout.String())
	}
}
