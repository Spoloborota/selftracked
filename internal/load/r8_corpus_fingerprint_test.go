package load_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// TC-IMP-120's load half (amendment `import-tasks-refuse-a-repeat-corpus`,
// task #239). The corpus re-import guard's registry is the append-only trail
// and not a new table, so its row rides the dump grammar `events` already has
// — but R8 is in DBOnly, which Build runs before the atomic rename, so without
// the fingerprint exemption every tracker that imported once would produce a
// dump that does not rebuild. This case is the one that would go red.
func TestCorpusFingerprintRowRebuilds(t *testing.T) {
	t.Parallel()
	db, err := schema.Open(filepath.Join(t.TempDir(), "src.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	entity := "corpus:" + strings.Repeat("0123456789abcdef", 4)
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO events (at, entity, event, detail) VALUES ('d', ?, 'import', 'json corpus c.json')`,
		entity); err != nil {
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
		t.Fatal("load → re-dump is not byte-identical with a fingerprint row present")
	}
	var got string
	if err := rebuilt.QueryRowContext(t.Context(),
		`SELECT entity FROM events WHERE event = 'import'`).Scan(&got); err != nil {
		t.Fatalf("the fingerprint row must survive the rebuild: %v", err)
	}
	if got != entity {
		t.Fatalf("want the fingerprint verbatim, got %q", got)
	}
}
