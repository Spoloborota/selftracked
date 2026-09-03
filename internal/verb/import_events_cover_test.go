package verb

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// Every story and every path row gets an `import` events row (§6.2, §10.1;
// amendment `import-events-cover-stories-and-paths`, task #238). A rehearsal
// import left 89 events rows against 199 imported entities: the importer wrote
// one row per task unconditionally and one aggregate row per epic that was
// terminal, received worklog rows or received a terminal story, and NEVER a
// row for a story as its own entity or for a path-dictionary row — while the
// migration guide claimed every imported entity got one.

// importEntities returns the entities of the instance's `import` events rows
// in seq order — the order the batch assembled them in, which is fixed and
// corpus-independent: the fingerprint, then the task rows, then the sorted
// story rows, then the sorted path rows, then the epic aggregates.
func importEntities(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(),
		`SELECT entity FROM events WHERE event = 'import' ORDER BY seq`)
	if err != nil {
		t.Fatalf("import events: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// fingerprintOf is the one entity a test cannot predict: the corpus SHA-256.
// Asserting the rest of the order against it keeps the ordering assertion
// exact without hard-coding a hash of the fixture's bytes.
func fingerprintOf(t *testing.T, db *sql.DB) string {
	t.Helper()
	return queryString(t, db,
		`SELECT entity FROM events WHERE event = 'import' AND entity GLOB 'corpus:*'`)
}

// TC-IMP-121: a declared, non-terminal, worklog-less story gets its own row,
// and so does a story materialized from the worklog alone. The first shape is
// the one that got NO events row ever before this amendment: its epic is not
// terminal, receives no worklog row and owns no terminal story, so the epic
// aggregate does not fire either.
func TestImportWritesAnEventsRowPerStory(t *testing.T) {
	t.Run("a-declared-non-terminal-story-under-a-bare-epic", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"stories":[{"epic":"e","id":"S1","title":"t","status":"PLANNED"}]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		if n := queryString(t, db,
			`SELECT COUNT(*) FROM events WHERE event='import' AND entity='epic:e/S1'`); n != "1" {
			t.Fatalf("want exactly one story import events row, got %s", n)
		}
		// The detail is the status the row was WRITTEN with — the
		// corpus-declared one in this door.
		if got := queryString(t, db,
			`SELECT detail FROM events WHERE event='import' AND entity='epic:e/S1'`); got != "import PLANNED" {
			t.Fatalf("want the declared status in the detail, got %q", got)
		}
		// The epic aggregate is untouched by this amendment and does not fire
		// here: not terminal, no worklog rows, no terminal story.
		if n := queryString(t, db,
			`SELECT COUNT(*) FROM events WHERE event='import' AND entity='epic:e'`); n != "0" {
			t.Fatalf("the epic aggregate's own gating must be unchanged, got %s rows", n)
		}
		assertDBGreen(t, db)
	})

	t.Run("a-story-materialized-from-the-worklog", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"}]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		if n := queryString(t, db, `SELECT COUNT(*) FROM stories`); n != "1" {
			t.Fatalf("the worklog must materialize its story; got %s", n)
		}
		// The materializing door's status is DERIVED from the episodes, and
		// the detail carries that derived value, not a constant.
		if got := queryString(t, db,
			`SELECT detail FROM events WHERE event='import' AND entity='epic:e/S1'`); got != "import IN-PROGRESS" {
			t.Fatalf("want the derived status in the detail, got %q", got)
		}
		assertDBGreen(t, db)
	})

	t.Run("a-story-already-in-the-instance-records-nothing", func(t *testing.T) {
		dir := gitRepo(t)
		// The first corpus writes the story and its row; the second corpus
		// only backfills worklog onto it, so the materializing door skips the
		// existing story and writes no second row. An events row records a
		// WRITE, not a fact.
		if err := importFile(t, dir, `{
			"epics":[{"slug":"e","goal":"g"}],
			"stories":[{"epic":"e","id":"S1","title":"t","status":"PLANNED"}]}`, true); err != nil {
			t.Fatalf("first import: %v", err)
		}
		if err := importOnce(t, dir,
			`{"worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"}]}`, true); err != nil {
			t.Fatalf("second import: %v", err)
		}
		db := openInstance(t, dir)
		if n := queryString(t, db,
			`SELECT COUNT(*) FROM events WHERE event='import' AND entity='epic:e/S1'`); n != "1" {
			t.Fatalf("a story that was not written again records nothing; want 1 row, got %s", n)
		}
		assertDBGreen(t, db)
	})
}

// TC-IMP-122: every imported path-dictionary row gets its own row, under the
// row's own `dictToken` — the identical token live `paths set`/`move` address
// in `events`. Both token shapes are driven: `CLASS@SCOPE` and the scope-less
// `CLASS`. assertDBGreen runs DBOnly, which is where R8's new path-token
// exemption is exercised: without it every one of these rows is a violation.
func TestImportWritesAnEventsRowPerPathRow(t *testing.T) {
	dir := gitRepo(t)
	if err := importFile(t, dir, `{
		"paths":[{"class":"src","scope":"web","root":"web/src"},
		         {"class":"docs","root":"docs"},
		         {"class":"a@b","root":"x/y"}]}`, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db := openInstance(t, dir)
	for token, want := range map[string]string{
		"src@web": "import src@web -> web/src",
		"docs":    "import docs -> docs",
		// The import door applies no shape rule to a class, so a class may
		// itself contain the token's separator. Its `dictToken` is then
		// `a@b` — the same string a scoped token would render — and R8 must
		// resolve it by trying every split, not only the leftmost.
		"a@b": "import a@b -> x/y",
	} {
		if n := queryString(t, db,
			`SELECT COUNT(*) FROM events WHERE event='import' AND entity=?`, token); n != "1" {
			t.Fatalf("want exactly one import events row for %q, got %s", token, n)
		}
		if got := queryString(t, db,
			`SELECT detail FROM events WHERE event='import' AND entity=?`, token); got != want {
			t.Fatalf("detail for %q: want %q, got %q", token, want, got)
		}
	}
	assertDBGreen(t, db)
}

// TC-IMP-123: a worklog row still gets no events row of its own — the §4
// grammar has no production for one, so neither import nor a live `worklog
// add` can mint one. The assertion is over the WHOLE set of import rows the
// batch wrote, in order: anything the amendment did not intend to add would
// show up here rather than being missed by a per-entity count.
func TestImportWritesNoEventsRowPerWorklogRow(t *testing.T) {
	dir := gitRepo(t)
	// One of every kind the corpus can carry: a path row, an epic, a declared
	// story, a task, and two worklog rows against that story.
	if err := importFile(t, dir, `{
		"paths":[{"class":"src","scope":"web","root":"web/src"}],
		"epics":[{"slug":"e","goal":"g"}],
		"stories":[{"epic":"e","id":"S1","title":"t","status":"IN-PROGRESS"}],
		"tasks":[{"title":"a task","status":"OPEN","date":"2026-01-02"}],
		"worklog":[{"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-02"},
		           {"epic":"e","story":"S1","state":"IN-PROGRESS","date":"2026-01-03"}]}`, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	db := openInstance(t, dir)
	if n := queryString(t, db, `SELECT COUNT(*) FROM worklog`); n != "2" {
		t.Fatalf("both worklog rows must land; got %s", n)
	}
	// The fixed assembly order: fingerprint, tasks, stories (sorted), paths
	// (sorted), epic aggregates. Five rows for six imported entities — the
	// two worklog rows contribute none of their own, and the epic's aggregate
	// is the only place their provenance is recorded.
	want := []string{fingerprintOf(t, db), "#1", "epic:e/S1", "src@web", "epic:e"}
	got := importEntities(t, db)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("import events entities: want %v, got %v", want, got)
	}
	// The epic aggregate still carries the per-worklog-row date-source map,
	// which is the worklog's whole trail and is unchanged by this amendment.
	if got := queryString(t, db,
		`SELECT detail FROM events WHERE event='import' AND entity='epic:e'`); got != "1:e 2:e" {
		t.Fatalf("the epic aggregate's source map must be unchanged, got %q", got)
	}
	assertDBGreen(t, db)
}
