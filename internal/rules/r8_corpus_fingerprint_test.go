package rules_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// R8's fingerprint exemption (§7; amendment
// `import-tasks-refuse-a-repeat-corpus`, task #239). An `import` events row
// whose entity is `corpus:` plus exactly 64 lowercase hex digits names no
// entity and is exempt from R8's existence half. The exemption is narrow on
// purpose and is a SHAPE CHECK, not a skip: R8 lives in DBOnly, which `load`
// runs, so an exemption keyed on the prefix alone would let any `corpus:…`
// token ride into a rebuilt database unjudged.
//
// Rows go in with raw SQL for the reason storyDB states: the subject is the
// rule, and driving the importer would drag the whole write pipeline into a
// query test. The green half's counterpart — that the importer writes exactly
// this shape — is `internal/verb`'s TC-IMP-116/117.

// fingerprintDB is a fresh tracker schema holding one events row.
func fingerprintDB(t *testing.T, entity, event string) *sql.DB {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := schema.Create(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO events (at, entity, event, detail) VALUES ('d', ?, ?, 'json corpus c.json')`,
		entity, event); err != nil {
		t.Fatalf("seed events (%s, %s): %v", entity, event, err)
	}
	return db
}

// hex64 is a well-formed fingerprint: 64 lowercase hex digits.
var hex64 = strings.Repeat("0123456789abcdef", 4)

// TC-IMP-120: a tracker holding a `corpus:` import row stays green under the
// rules `load` runs, and every near miss stays red.
func TestR8CorpusFingerprintExemption(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		entity  string
		event   string
		wantRed bool
	}{
		// The shape the importer writes: green, so a post-import dump still
		// rebuilds.
		"well-formed-fingerprint-on-an-import-event": {"corpus:" + hex64, "import", false},
		// The event half of the qualifier: the prefix buys nothing on any
		// other event name, so no other row family can borrow the exemption.
		"the-same-token-on-a-create-event": {"corpus:" + hex64, "create", true},
		// The token half, three near misses: one digit short, one digit long,
		// and an uppercase digit. Each parses as a §4 artifact reference and
		// then fails existence, which is the pre-amendment verdict.
		"sixty-three-digits":  {"corpus:" + hex64[:63], "import", true},
		"sixty-five-digits":   {"corpus:" + hex64 + "a", "import", true},
		"an-uppercase-digit":  {"corpus:" + strings.ToUpper(hex64), "import", true},
		"a-non-hex-character": {"corpus:" + hex64[:63] + "g", "import", true},
		// An `import` row naming a real §4 reference stays in scope: the
		// importer's own per-task and per-epic rows are exactly these, and
		// exempting them would excuse a trail-less terminal state.
		"an-import-event-naming-a-task-that-does-not-exist": {"#7", "import", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db := fingerprintDB(t, tc.entity, tc.event)
			vs, err := rules.DBOnly(context.Background(), db)
			if err != nil {
				t.Fatalf("DBOnly: %v", err)
			}
			var r8 []string
			for _, v := range vs {
				if v.Rule == "R8" {
					r8 = append(r8, v.Message)
				}
			}
			if tc.wantRed && len(r8) == 0 {
				t.Fatalf("entity %q on a %q event must stay R8's business", tc.entity, tc.event)
			}
			if !tc.wantRed && len(r8) != 0 {
				t.Fatalf("the fingerprint names no entity and must be exempt; got %v", r8)
			}
		})
	}
}
