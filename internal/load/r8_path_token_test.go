package load_test

import (
	"path/filepath"
	"testing"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// TC-IMP-122's load half (amendment `import-events-cover-stories-and-paths`,
// task #238). The per-path-row `import` events row rides the dump grammar
// `events` already has — but its entity is a `dictToken` and not a §4
// reference, and R8 is in DBOnly, which Build runs before the atomic rename.
// Without R8's path-token exemption every tracker that imported a `paths[]`
// row would produce a dump that does not rebuild. This case is the one that
// would go red.
func TestPathTokenImportRowRebuilds(t *testing.T) {
	t.Parallel()
	db, err := schema.Open(filepath.Join(t.TempDir(), "src.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	// Both token shapes: `CLASS@SCOPE` and the scope-less `CLASS`.
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES
		 ('src', 'web', 'web/src', 1), ('docs', '', 'docs', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO events (at, entity, event, detail) VALUES
		 ('d', 'src@web', 'import', 'import src@web -> web/src'),
		 ('d', 'docs', 'import', 'import docs -> docs')`); err != nil {
		t.Fatal(err)
	}
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	rebuilt := buildFrom(t, text)
	again, err := dump.Serialize(t.Context(), rebuilt)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(text) {
		t.Fatal("load → re-dump is not byte-identical with per-path import rows present")
	}
	var n int
	if err := rebuilt.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM events WHERE event = 'import'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("both path import rows must survive the rebuild, got %d", n)
	}
}
