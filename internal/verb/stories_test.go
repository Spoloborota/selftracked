package verb

import (
	"database/sql"
	"math"
	"path/filepath"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// storyNumDB is a fresh schema holding one BACKLOG epic and the story ids
// the case needs, seeded by direct INSERT because `story add` is the door
// under test and the saturated id is one it would never mint.
func storyNumDB(t *testing.T, ids ...string) *sql.DB {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'g', 'BACKLOG', 'd')`); err != nil {
		t.Fatalf("seed epic: %v", err)
	}
	for _, id := range ids {
		if _, err := db.ExecContext(t.Context(),
			`INSERT INTO stories (epic, id, title) VALUES ('e', ?, 't')`, id); err != nil {
			t.Fatalf("seed story %s: %v", id, err)
		}
	}
	return db
}

// TestMaxStoryNumScansASaturatedID is the regression for task #71: an epic
// whose highest story id saturates int64 used to poison `story add` for
// that epic forever. The suffix reaches the query through `load` and
// `import`, which replay a dump under the schema's CHECKs alone, and
// `id GLOB 'S[0-9]*'` admits any run of digits — so the value is reachable
// without any verb ever minting it.
//
// What the successor is at the very top is #73's bound to set; what this
// pins is that the scan itself survives every value an int64 holds, so the
// door reaches its own verdict instead of dying as an infrastructure error.
func TestMaxStoryNumScansASaturatedID(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		seed []string
		want int64
	}{
		"an epic with no stories starts at zero": {want: 0},
		"the highest suffix wins, not the last inserted": {
			seed: []string{"S1", "S7", "S3"}, want: 7,
		},
		"a saturated suffix scans as int64": {
			seed: []string{"S1", "S9223372036854775807"}, want: math.MaxInt64,
		},
		// CAST clamps anything above the range to the same ceiling, so a
		// longer run of digits is the same crash by another spelling.
		"a suffix past the range clamps to the ceiling": {
			seed: []string{"S99223372036854775807"}, want: math.MaxInt64,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db := storyNumDB(t, tc.seed...)
			var got int64
			if err := inTx(t, db, func(tx *sql.Tx) error {
				var err error
				got, err = maxStoryNum(t.Context(), tx, "e")
				return err
			}); err != nil {
				t.Fatalf("maxStoryNum: %v", err)
			}
			if got != tc.want {
				t.Errorf("maxStoryNum = %d, want %d", got, tc.want)
			}
		})
	}
}
