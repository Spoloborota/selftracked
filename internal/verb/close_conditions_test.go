//nolint:lll // white-box: conditions (2)/(5) are unreachable through the S6 CLI (verbs write status+worklog atomically, worklog is append-only), so the fixture seeds the pathological state directly; import (S9) reaches it live
package verb

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// fixtureEpic is the one epic every case in this file works on — the slug
// freshEpicDB seeds and the seed helpers spell into their SQL.
const fixtureEpic = "e"

// TestCloseConditionsUnreachableViaCLI proves epic-close conditions (2)
// and (5) — INV-282, INV-285 — which the S6 close review showed cannot be
// produced through the verb surface: story done/dissolve always write the
// terminal status and its matching worklog row together, and worklog is
// append-only, so a DONE story with a non-terminal last episode (2) or a
// DONE story with no commits-bearing worklog row (5) only arises from a
// raw INSERT — which import (S9) can do, and which this test simulates.
func TestCloseConditionsUnreachableViaCLI(t *testing.T) {
	t.Parallel()

	t.Run("condition-2-non-terminal-last-episode", func(t *testing.T) {
		t.Parallel()
		db := freshEpicDB(t)
		seedTwoDoneStories(t, db)
		// A raw, contiguous, NON-correction worklog row appended AFTER
		// S1's DONE row, in a non-terminal state — the import-shaped
		// tamper condition (2) exists to catch.
		execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state)
		             VALUES ('e', (SELECT MAX(seq)+1 FROM worklog WHERE epic='e'), 'S1', 'd', 'IN-PROGRESS')`)
		blockers := closeNow(t, db)
		assertBlocker(t, blockers, "(2) story S1's last episode is not terminal")
	})

	t.Run("condition-5-done-story-without-commits", func(t *testing.T) {
		t.Parallel()
		db := freshEpicDB(t)
		// A DONE story whose only DONE worklog row carries empty commits —
		// story done requires --commits, so this is only reachable by a
		// raw insert (import).
		execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
		execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S2', 't', 'DISSOLVED')`)
		execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state, commits)
		             VALUES ('e', 1, 'S1', 'd', 'DONE', '')`)
		blockers := closeNow(t, db)
		assertBlocker(t, blockers, "(5) DONE story S1 has no DONE worklog row with commits")
	})

	t.Run("condition-5-legacy-commits-pass", func(t *testing.T) {
		t.Parallel()
		// `legacy: reason` IS non-empty, so it satisfies (5) visibly.
		db := freshEpicDB(t)
		execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
		execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S2', 't', 'DISSOLVED')`)
		execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state, commits)
		             VALUES ('e', 1, 'S1', 'd', 'DONE', 'legacy: imported')`)
		blockers := closeNow(t, db)
		for _, b := range blockers {
			if strings.HasPrefix(b, "(5)") {
				t.Fatalf("legacy: commits should satisfy condition 5, got blocker %q", b)
			}
		}
	})

	// TC-REG-20's condition-(5) half (#114): the DONE-with-commits witness
	// must be an ORIGINAL row. §5.7's correction-exclusion list names close
	// rule (5) beside rule (2) (amendment
	// `close-conditions-state-their-qualifiers`), and this is where the
	// qualifier is asserted, because it is reachable through NO door: `story
	// done --commits` forces the original row's commits non-empty, and
	// neither `import` reader carries a `corrects` cell. What the conjunct
	// binds is the raw-SQL and §8.5 `load` producers §1.1 leaves open — which
	// is what this seed simulates. Dropping `w.corrects IS NULL` from the
	// condition-(5) query makes this case pass the close.
	t.Run("condition-5-correction-is-not-a-witness", func(t *testing.T) {
		t.Parallel()
		db := freshEpicDB(t)
		execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
		execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S2', 't', 'DISSOLVED')`)
		// The original DONE row carries no commits — the state condition (5)
		// exists to catch — and the only commits-bearing DONE row for S1 is a
		// CORRECTION of it.
		execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state, commits)
		             VALUES ('e', 1, 'S1', 'd', 'DONE', '')`)
		execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state, commits, corrects)
		             VALUES ('e', 2, 'S1', 'd', 'DONE', 'abcdef1', 1)`)
		blockers := closeNow(t, db)
		assertBlocker(t, blockers, "(5) DONE story S1 has no DONE worklog row with commits")
	})

	// The domain half of TC-REG-20, at the unit layer: condition (2) reads
	// STORY rows, so a non-terminal trailing `V-` row is not a blocker. The
	// end-to-end case — the import door that produces this state on a
	// non-CLOSED epic — is TC-REG-20's txtar; this asserts the predicate
	// itself, which is where the `story GLOB 'S[0-9]*'` conjunct lives.
	t.Run("condition-2-domain-excludes-v-rows", func(t *testing.T) {
		t.Parallel()
		db := freshEpicDB(t)
		seedTwoDoneStories(t, db)
		execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state)
		             VALUES ('e', 3, 'V-1', 'd', 'IN-PROGRESS')`)
		for _, b := range closeNow(t, db) {
			if strings.HasPrefix(b, "(2)") {
				t.Fatalf("a V- row is outside condition (2)'s domain, got blocker %q", b)
			}
		}
	})
}

// TestCloseConditionFourNamesTheParkedWayOut: condition (4) names a parked
// blocker with the way out §6.2's `epic` row asks for — unpark or `edit
// --detach` — as dissolve does (#365); an unparked blocker keeps its status
// in the message.
func TestCloseConditionFourNamesTheParkedWayOut(t *testing.T) {
	t.Parallel()
	db := freshEpicDB(t)
	seedTwoDoneStories(t, db)
	execSeed(t, db, `INSERT INTO tasks (id, title, status, parked, epic, created_at, updated_at)
	             VALUES (1, 't', 'OPEN', 'waits', 'e', 'd', 'd')`)
	execSeed(t, db, `INSERT INTO tasks (id, title, status, epic, created_at, updated_at)
	             VALUES (2, 't', 'IN-REVIEW', 'e', 'd', 'd')`)
	blockers := closeNow(t, db)
	assertBlocker(t, blockers, "(4) task #1 is parked here — unpark it or edit --detach")
	assertBlocker(t, blockers, "(4) task #2 (IN-REVIEW) is homed here")
}

func freshEpicDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	execSeed(t, db, `INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'ACTIVE', 'd')`)
	return db
}

func seedTwoDoneStories(t *testing.T, db *sql.DB) {
	t.Helper()
	execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S1', 't', 'DONE')`)
	execSeed(t, db, `INSERT INTO stories (epic, id, title, status) VALUES ('e', 'S2', 't', 'DONE')`)
	execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state, commits)
	             VALUES ('e', 1, 'S1', 'd', 'DONE', 'abc')`)
	execSeed(t, db, `INSERT INTO worklog (epic, seq, story, date, state, commits)
	             VALUES ('e', 2, 'S2', 'd', 'DONE', 'def')`)
}

func execSeed(t *testing.T, db *sql.DB, q string) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), q); err != nil {
		t.Fatalf("seed %q: %v", q, err)
	}
}

// closeNow runs the blocker evaluation inside a transaction (as the verb
// does) and rolls back — the test inspects the blocker list, not a commit.
// The slug is the fixture's, not a parameter: every case in this file works
// on the one epic freshEpicDB seeds, and a parameter that only ever takes
// one value invites a caller to believe otherwise.
func closeNow(t *testing.T, db *sql.DB) []string {
	t.Helper()
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	blockers, _, err := closeBlockers(context.Background(), tx, fixtureEpic, approveEverything)
	if err != nil {
		t.Fatalf("closeBlockers: %v", err)
	}
	return blockers
}

func assertBlocker(t *testing.T, blockers []string, want string) {
	t.Helper()
	if !slices.Contains(blockers, want) {
		t.Fatalf("blocker %q not found in %v", want, blockers)
	}
}
