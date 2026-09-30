package rules

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// TestR17ScansEveryTextColumn holds textScans to its own claim — "every TEXT
// column of §5's schema" — against the DDL this binary builds, in both
// directions: a TEXT column no scan names is a value R17 never judges (the
// gap schema v3's `tasks.story` and `story_artifacts` opened), and a scanned
// column the schema lacks is a query that fails at verify time.
func TestR17ScansEveryTextColumn(t *testing.T) {
	t.Parallel()

	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}

	want := map[string][]string{}
	tables := queryStrings(t, db,
		`SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	for _, table := range tables {
		want[table] = queryStrings(t, db,
			`SELECT name FROM pragma_table_info(?) WHERE type = 'TEXT' ORDER BY cid`, table)
	}

	got := map[string][]string{}
	for _, sc := range textScans {
		for _, c := range sc.cols {
			got[sc.table] = append(got[sc.table], c.name)
		}
	}

	for table, cols := range want {
		for _, col := range cols {
			if !slices.Contains(got[table], col) {
				t.Errorf("%s.%s is a TEXT column no R17 scan names", table, col)
			}
		}
	}
	for table, cols := range got {
		for _, col := range cols {
			if !slices.Contains(want[table], col) {
				t.Errorf("R17 scans %s.%s, which is not a TEXT column of the schema", table, col)
			}
		}
	}
}

// queryStrings drains a one-column query into a slice.
func queryStrings(t *testing.T, db *sql.DB, q string, args ...any) []string {
	t.Helper()

	rows, err := db.QueryContext(t.Context(), q, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
