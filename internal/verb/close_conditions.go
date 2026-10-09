package verb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Spoloborota/selftracked/internal/approval"
)

// closeBlockers evaluates §6.4's six refusal conditions and returns the
// COMPLETE list — a failed close names every blocker at once, not the
// first. It also runs `criteria check` (condition 3), whose per-criterion
// output rides back for printing on success.
func closeBlockers(ctx context.Context, tx *sql.Tx, slug string, approved approvalCheck) ([]string, []string, error) {
	blockers, err := storyConditions(ctx, tx, slug)
	if err != nil {
		return nil, nil, err
	}

	// (2) the LAST non-correction worklog row of every story terminal.
	// The `story GLOB 'S[0-9]*'` conjunct is the condition's DOMAIN, stated
	// in §6.4 by the amendment `close-conditions-state-their-qualifiers`:
	// the predicate reads a STORY's episodes, and a `V-` row is post-close
	// validation rather than any story's episode. It is load-bearing where a
	// `V-` row reaches a non-CLOSED epic through `import` — R4 reports that
	// combination detectively rather than gating it — because without the
	// conjunct a non-terminal trailing V-row would hold the close hostage
	// with no verb able to append a terminal one (V-rows require CLOSED).
	rows, err := tx.QueryContext(ctx, `
		SELECT w.story FROM worklog w
		WHERE w.epic = ?1 AND w.corrects IS NULL AND w.story GLOB 'S[0-9]*'
		  AND w.seq = (SELECT MAX(w2.seq) FROM worklog w2
		               WHERE w2.epic = w.epic AND w2.story = w.story AND w2.corrects IS NULL)
		  AND w.state NOT IN ('DONE','DISSOLVED')`, slug)
	if err != nil {
		return nil, nil, fmt.Errorf("close conditions: %w", err)
	}
	blockers, err = drainStrings(rows, blockers, "(2) story %s's last episode is not terminal")
	if err != nil {
		return nil, nil, err
	}

	// (3) criteria.
	checkBlockers, output, err := criteriaBlockers(ctx, tx, slug, approved)
	if err != nil {
		return nil, nil, err
	}
	blockers = append(blockers, checkBlockers...)

	// (4) no open task homed to the epic. A parked blocker names its way
	// out, as dissolveBlockers does (§6.2's `epic` row).
	trows, err := tx.QueryContext(ctx, `
		SELECT '#' || id || CASE WHEN parked <> ''
			THEN ' is parked here — unpark it or edit --detach'
			ELSE ' (' || status || ') is homed here' END
		FROM tasks WHERE epic = ?1 AND status IN ('OPEN','IN-REVIEW','NEEDS-TRIAGE')`, slug)
	if err != nil {
		return nil, nil, fmt.Errorf("close conditions: %w", err)
	}
	blockers, err = drainStrings(trows, blockers, "(4) task %s")
	if err != nil {
		return nil, nil, err
	}

	// (5) every DONE story has a DONE worklog row with non-empty commits
	// (`legacy:` passes, visibly — it IS non-empty). The witness must be an
	// ORIGINAL row — `w.corrects IS NULL` — which §5.7's correction-exclusion
	// list now names alongside R6, R10's idle clock and close rule (2)
	// (amendment `close-conditions-state-their-qualifiers`): a correction
	// mirrors a row's state and does not testify that work landed. The
	// conjunct is LATENT-DEFENSIVE and kept as such: every sanctioned door
	// forces the original DONE row's commits non-empty (`story done
	// --commits` is required; neither `import` reader carries a `corrects`
	// cell), so no reachable state turns on it. What it binds is the raw-SQL
	// and §8.5 `load` producers §1.1 leaves open — dropping it would make a
	// correction row sufficient evidence there.
	drows, err := tx.QueryContext(ctx, `
		SELECT s.id FROM stories s WHERE s.epic = ?1 AND s.status = 'DONE'
		AND NOT EXISTS (SELECT 1 FROM worklog w
			WHERE w.epic = s.epic AND w.story = s.id AND w.state = 'DONE'
			  AND w.commits <> '' AND w.corrects IS NULL)`, slug)
	if err != nil {
		return nil, nil, fmt.Errorf("close conditions: %w", err)
	}
	blockers, err = drainStrings(drows, blockers, "(5) DONE story %s has no DONE worklog row with commits")
	if err != nil {
		return nil, nil, err
	}
	return blockers, output, nil
}

// criteriaBlockers is condition (3): every runnable approved on this
// machine, runnables re-executed now, non-runnables met=1. An unapproved
// criterion or a record that cannot be read is a blocker LINE, not a
// refusal: §6.4's list stays complete, and the attested half is still
// checked. A git failure is the one error here — met before the list is
// built, as `criteria check` meets it. The per-criterion output rides back
// for printing on success.
func criteriaBlockers(
	ctx context.Context, tx *sql.Tx, slug string, approved approvalCheck,
) ([]string, []string, error) {
	run, err := runCriteria(ctx, tx, slug, true, approved)
	if err != nil {
		return nil, nil, err
	}
	var blockers []string
	if run.recordErr != nil {
		blockers = append(blockers, recordBlocker(run.recordErr))
	}
	for _, seq := range run.unapproved {
		blockers = append(blockers, unapprovedBlocker(slug, seq))
	}
	blockers = append(blockers, run.attested...)
	blockers = append(blockers, run.failedRuns...)
	return blockers, run.output, nil
}

// storyConditions covers (1) every story terminal and (6) the ratified
// cardinality floor.
func storyConditions(ctx context.Context, tx *sql.Tx, slug string) ([]string, error) {
	var blockers []string
	var stories, terminal int64
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*), COUNT(CASE WHEN status IN ('DONE','DISSOLVED') THEN 1 END)
		FROM stories WHERE epic = ?`, slug).Scan(&stories, &terminal)
	if err != nil {
		return nil, fmt.Errorf("close conditions: %w", err)
	}
	const minStories = 2
	if stories < minStories {
		blockers = append(blockers, fmt.Sprintf(
			"(6) the epic has %d stor(y/ies); a goal that never decomposed past one closes as a task, not an epic",
			stories))
	}
	if terminal < stories {
		nrows, err := tx.QueryContext(ctx,
			`SELECT id FROM stories WHERE epic = ? AND status NOT IN ('DONE','DISSOLVED') ORDER BY id`, slug)
		if err != nil {
			return nil, fmt.Errorf("close conditions: %w", err)
		}
		blockers, err = drainStrings(nrows, blockers, "(1) story %s is not terminal")
		if err != nil {
			return nil, err
		}
	}
	return blockers, nil
}

// runCriteria is condition (3)'s engine, shared with the standalone
// `criteria check`: every `$ `-prefixed criterion executes (repo root,
// inherited env, per-command timeout, stop at first failure), pass/fail
// plus timestamp lands as evidence, and a failing re-run flips met 1→0
// so regressions cannot stay green. The two blocker classes return
// SEPARATELY because the two callers weigh them differently: the epic
// close blocks on both, the standalone check exits 1 only for a failed
// RUNNABLE criterion — an unmet owner-attested criterion is close
// condition (3)'s business, not a check failure (§6.2; found by the S10
// dogfood as task #7, where the shared list made the standalone verb
// report "a runnable criterion failed" with every runnable green).
// persist=false makes the run report-only: the criteria execute and their
// lines come back, but nothing is written. That branch exists for a
// terminal epic's `criteria check`, whose acceptance record must survive
// the diagnostic (amendment `terminal-epics-refuse-reopening-writes`).
//
// Before the first command runs, every runnable criterion must be approved
// on this machine (§6.2, amendment
// `runnable-criteria-run-only-when-approved-here`): `approved` is consulted
// once, only when the epic holds a runnable criterion, and if one is
// unapproved — or the record cannot be read — NO runnable criterion
// executes, the approved ones included, and nothing is recorded for them;
// the attested half is still walked so a close's list is complete. A git
// failure returns as the error; a *RecordError rides in the result, since
// the two callers answer it differently.
func runCriteria(
	ctx context.Context, tx *sql.Tx, slug string, persist bool, approved approvalCheck,
) (criteriaRun, error) {
	var run criteriaRun
	crits, err := loadCriteria(ctx, tx, slug)
	if err != nil {
		return run, err
	}
	runnables := run.classify(crits)
	if len(runnables) == 0 {
		return run, nil
	}
	if err := run.gate(ctx, runnables, approved); err != nil || run.recordErr != nil || len(run.unapproved) > 0 {
		return run, err
	}
	return run, run.execute(ctx, tx, slug, runnables, persist)
}

// classify splits the epic's criteria by §5.4's prefix: the attested half
// is counted and its unmet rows become blocker lines here; the runnable
// half is returned for the gate and the run.
func (r *criteriaRun) classify(crits []crit) []crit {
	runnables := make([]crit, 0, len(crits))
	for _, c := range crits {
		if _, isRunnable := runnableCommand(c.criterion); isRunnable {
			runnables = append(runnables, c)
			continue
		}
		r.counts.attested++
		if c.met != 1 {
			r.attested = append(r.attested,
				fmt.Sprintf("(3) criterion %d is owner-attested and not met", c.seq))
		}
	}
	return runnables
}

// execute runs the approved runnables in seq order, stopping at the first
// failure (§6.2): later runnables are not executed and enter no count.
func (r *criteriaRun) execute(ctx context.Context, tx *sql.Tx, slug string, runnables []crit, persist bool) error {
	for _, c := range runnables {
		cmd, _ := runnableCommand(c.criterion)
		line, blocker, err := runOne(ctx, tx, slug, c.seq, cmd, persist)
		if err != nil {
			return err
		}
		r.output = append(r.output, line)
		if blocker != "" {
			r.failedRuns = append(r.failedRuns, blocker)
			break
		}
	}
	r.counts.executed = len(r.output)
	r.counts.passed = r.counts.executed - len(r.failedRuns)
	return nil
}

// gate consults the approval record for the runnable criteria and fills
// unapproved (in seq order) or recordErr. Only a *RecordError is kept in
// the result; anything else — git absent, git refusing — is the error.
func (r *criteriaRun) gate(ctx context.Context, runnables []crit, approved approvalCheck) error {
	isApproved, err := approved(ctx)
	if err != nil {
		if rerr, ok := errors.AsType[*approval.RecordError](err); ok {
			r.recordErr = rerr
			return nil
		}
		return err
	}
	for _, c := range runnables {
		if !isApproved(c.criterion) {
			r.unapproved = append(r.unapproved, c.seq)
		}
	}
	return nil
}

// criteriaRun is one pass of the engine: the blocker lines of the two
// classes, the per-criterion output lines, the counts, and the approval
// gate's findings — the SEQs this machine has not approved, or the record
// failure that stopped the gate before it could answer.
type criteriaRun struct {
	attested   []string
	failedRuns []string
	output     []string
	unapproved []int64
	recordErr  error
	counts     checkCounts
}

// checkCounts is what one pass can honestly be counted as: the runnable
// criteria that EXECUTED (stop-at-first-failure leaves later ones out of
// both counts), how many of those passed, and the owner-attested criteria
// the pass counted without judging — attested is a tally, never a verdict,
// since those belong to close condition (3).
type checkCounts struct {
	executed int
	passed   int
	attested int
}

type crit struct {
	seq       int64
	criterion string
	met       int64
}

func loadCriteria(ctx context.Context, tx *sql.Tx, slug string) ([]crit, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT seq, criterion, met FROM epic_criteria WHERE epic = ? ORDER BY seq`, slug)
	if err != nil {
		return nil, fmt.Errorf("criteria: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var crits []crit
	for rows.Next() {
		var c crit
		if err := rows.Scan(&c.seq, &c.criterion, &c.met); err != nil {
			return nil, fmt.Errorf("criteria: %w", err)
		}
		crits = append(crits, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("criteria: %w", err)
	}
	return crits, nil
}

// runOne executes a single runnable criterion, records its evidence, and
// applies the regression flip (met 1→0 on failure).
func runOne(ctx context.Context, tx *sql.Tx, slug string, seq int64, cmd string, persist bool) (string, string, error) {
	pass, detail := executeCriterion(ctx, cmd)
	evidence := fmt.Sprintf("%s %s @ %s", map[bool]string{true: "PASS", false: "FAIL"}[pass], detail, now())
	line := fmt.Sprintf("criterion %d: %s", seq, evidence)
	met := int64(0)
	if pass {
		met = 1
	}
	if persist {
		// The gate is asserted over the assembled value, not skipped. By
		// construction it cannot fire: `detail` is the criterion's own text
		// (gated at `criteria add`/`criteria edit`) plus, on a failure, the
		// normalized capture, and the verdict and timestamp are literals.
		// That is the point — a future widening of §8.1's write-time rule
		// that the sink does not mirror becomes a loud failure here rather
		// than a stored violation and an R17 finding on a live tracker
		// (amendment `the-evidence-sink-normalizes-what-it-captures`).
		if err := validateText("evidence", evidence); err != nil {
			return "", "", err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE epic_criteria SET met = ?, evidence = ? WHERE epic = ? AND seq = ?`,
			met, evidence, slug, seq); err != nil {
			return "", "", err //nolint:wrapcheck // constraint codes ride to the mapper
		}
	}
	blocker := ""
	if !pass {
		blocker = fmt.Sprintf("(3) criterion %d failed: %s", seq, cmd)
	}
	return line, blocker, nil
}

// runnableCommand classifies one criterion by §5.4's prefix: a criterion
// STARTING WITH `$ ` is runnable and everything after the prefix is the
// shell command. The boundary is the prefix itself — the two-character
// `$ ` is a runnable criterion with an empty command, not an attested one.
//
// The strict `>` this test carried until task #119 put the bare prefix on
// the attested side, which is the one classification no surface can
// correct: `criteria met` hand-attested it (its runnable guard reads this
// same function), and close condition (3) then read `met=1` without
// executing anything, so a criterion whose whole text is the runnable
// marker closed an epic on an owner's word. `criteria add` now refuses
// that shape at the door (criteriaAdd), so only rows predating the gate —
// or arriving through `import`, `load` or raw SQL — reach here, and they
// execute only once this machine approved their text (§6.2), their evidence
// recorded, rather than being attestable; the bare prefix is approvable by
// no door.
func runnableCommand(criterion string) (string, bool) {
	return strings.CutPrefix(criterion, "$ ")
}
