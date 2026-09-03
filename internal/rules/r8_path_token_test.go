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

// R8's path-token exemption (§7; amendment
// `import-events-cover-stories-and-paths`, task #238). Once the importer began
// writing one `import` events row per imported path-dictionary row, R8 met an
// entity that is not a §4 reference at all: `dictToken` renders `CLASS` or
// `CLASS@SCOPE`, with no colon, and the existing carve-out skips that token
// only under the `paths`, `config` and `gate-skip` event names. Without this
// exemption every path row the importer writes flips R8 red on landing, and
// `load`'s DBOnly pass refuses the very dump the amendment produces.
//
// The exemption is NOT a skip: unlike the corpus fingerprint's shape check,
// it performs the real existence lookup R8 promises everywhere else, because
// the token names a real row. Rows go in with raw SQL for the reason the
// fingerprint test states — the subject is the rule, not the write pipeline;
// the writer's own half is internal/verb's TC-IMP-122.

// pathTokenDB is a fresh tracker schema holding one events row and, when
// class is non-empty, one path_dictionary row for it to name.
func pathTokenDB(t *testing.T, entity, event, class, scope string) *sql.DB {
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
	if class != "" {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES (?, ?, 'r', 1)`,
			class, scope); err != nil {
			t.Fatalf("seed path_dictionary (%s, %s): %v", class, scope, err)
		}
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO events (at, entity, event, detail) VALUES ('d', ?, ?, 'import x -> r')`,
		entity, event); err != nil {
		t.Fatalf("seed events (%s, %s): %v", entity, event, err)
	}
	return db
}

// TC-IMP-122's rule half: the token resolves against the dictionary, or the
// entity stays red.
func TestR8PathTokenExemption(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		entity       string
		event        string
		class, scope string // the seeded dictionary row, "" for none
		wantRed      bool
	}{
		// The two shapes the importer writes, each naming a live row.
		"a-scoped-token-whose-row-exists":     {"src@web", "import", "src", "web", false},
		"a-scope-less-token-whose-row-exists": {"docs", "import", "docs", "", false},
		// The existence half is real, not a skip: an `import` entity that
		// parses as nothing and names no dictionary row is still red.
		"a-scoped-token-with-no-row":     {"src@web", "import", "", "", true},
		"a-scope-less-token-with-no-row": {"docs", "import", "", "", true},
		// The scope half is part of the key: the same class under a different
		// scope is a different row and does not resolve the entity.
		"the-right-class-under-the-wrong-scope": {"src@web", "import", "src", "api", true},
		// The event half of the qualifier: the fallback belongs to `import`
		// alone, so no other event name can borrow it for an unparseable
		// entity.
		"the-same-token-on-a-create-event": {"src@web", "create", "src", "web", true},
		// The pre-existing carve-out is untouched: a `paths` event's entity is
		// skipped by event NAME, before any lookup, so it stays green even
		// with no dictionary row behind it (the row a `paths move` retires).
		"a-paths-event-stays-exempt-by-name": {"src@web", "paths", "", "", false},
		// The `@` in a token is NOT fixed at one position: the import door
		// applies no shape rule to class or scope, so every candidate split is
		// tried and any one of them resolving is enough. All three readings of
		// `a@b@c` are live somewhere, and each must resolve on its own.
		"a-class-that-itself-contains-an-at": {"a@b", "import", "a@b", "", false},
		"the-leftmost-at-is-the-boundary":    {"a@b@c", "import", "a", "b@c", false},
		"the-rightmost-at-is-the-boundary":   {"a@b@c", "import", "a@b", "c", false},
		// The trying is exhaustive, not lax: an entity full of `@` whose every
		// reading names no row is still red.
		"an-at-token-no-split-resolves": {"a@b@c", "import", "x", "y", true},
		// The fingerprint exemption is unchanged and does not depend on a
		// dictionary row.
		"the-corpus-fingerprint-stays-exempt": {"corpus:" + hex64, "import", "", "", false},
		// A malformed `import` entity is still caught: this one parses as
		// nothing and names no row.
		"a-malformed-import-entity": {"epic:", "import", "", "", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db := pathTokenDB(t, tc.entity, tc.event, tc.class, tc.scope)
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
				t.Fatalf("entity %q on a %q event must be resolved, got %v", tc.entity, tc.event, r8)
			}
		})
	}
}

// The residue the amendment states rather than hides: a path class that is a
// bare positive integer is ambiguous with the §4 task grammar and resolves as
// a TASK reference before the path fallback is reached, so such a row is red
// unless a task of that id exists. Pinned so the reading is a decision on the
// record and not an accident nobody noticed.
func TestR8NumericPathClassResolvesAsATask(t *testing.T) {
	t.Parallel()
	db := pathTokenDB(t, "7", "import", "7", "")
	vs, err := rules.DBOnly(context.Background(), db)
	if err != nil {
		t.Fatalf("DBOnly: %v", err)
	}
	var found bool
	for _, v := range vs {
		if v.Rule == "R8" && strings.Contains(v.Message, "does not exist") {
			found = true
		}
	}
	if !found {
		t.Fatal("a numeric class parses as a task reference and fails existence, not the path fallback")
	}
}
