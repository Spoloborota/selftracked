package dump

import (
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// TestEveryTableDeclaresItsFullPKOrder is the white-box half of the §8.1
// row-order contract. The black-box fixtures cannot kill an ORDER BY
// removal: SQLite happens to scan rowid tables in rowid order and WITHOUT
// ROWID tables in PK order, so today's engine returns sorted rows either
// way — but that is a coincidence of storage, not a contract, and the
// serializer must not lean on it. This test makes the explicit ordering
// declaration itself load-bearing (found as a surviving mutant during the
// S3 mutation round).
func TestEveryTableDeclaresItsFullPKOrder(t *testing.T) {
	t.Parallel()

	if len(tables) == 0 {
		t.Fatal("no tables declared")
	}
	for _, tb := range tables {
		if strings.TrimSpace(tb.orderBy) == "" {
			t.Errorf("%s: no ORDER BY declared; row order would ride on scan-order luck", tb.name)
		}
		if strings.TrimSpace(tb.columns) == "" {
			t.Errorf("%s: no explicit column list", tb.name)
		}
	}
	if tables[len(tables)-1].name != "events" {
		t.Errorf("events is not the last table; the append-only tail must be the diff's tail")
	}
}

// TestTableOrderIsParentsBeforeChildren holds the emission order to every
// foreign key the compiled-in DDL declares: the referenced table is emitted
// before the referencing one. The loader replays a dump in file order with
// foreign keys on, and the spec leans on that per-row check — a forward
// `dup_of` "produces a dump that does not rebuild" (§6.2's set-status row) —
// so a child table ahead of its parent makes every dump holding a reference
// unloadable. Schema version 3's tasks.story did exactly that while the
// order stayed the DDL's; this test is the guard that was missing.
func TestTableOrderIsParentsBeforeChildren(t *testing.T) {
	t.Parallel()

	db, err := schema.Open(filepath.Join(t.TempDir(), "order.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	order := TableOrder()
	for i, child := range order {
		for _, parent := range fkParents(t, db, child) {
			if parent == child {
				continue // a self-reference is ordered by the table's own ORDER BY
			}
			j := slices.Index(order, parent)
			if j < 0 {
				t.Errorf("%s references %s, which the serializer does not emit", child, parent)
			} else if j > i {
				t.Errorf("%s (position %d) references %s, emitted later (position %d)", child, i, parent, j)
			}
		}
	}
}

// fkParents lists the tables one table's foreign keys reference, each once —
// a composite key names its parent on every one of its columns.
func fkParents(t *testing.T, db *sql.DB, table string) []string {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), `SELECT DISTINCT "table" FROM pragma_foreign_key_list(?)`, table)
	if err != nil {
		t.Fatalf("%s: foreign_key_list: %v", table, err)
	}
	defer func() { _ = rows.Close() }()
	var parents []string
	for rows.Next() {
		var parent string
		if err := rows.Scan(&parent); err != nil {
			t.Fatal(err)
		}
		parents = append(parents, parent)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return parents
}
