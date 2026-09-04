package verb_test

import (
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/verb"
)

// TC-ART-49's legacy leg (#208). The glyph refusal sits on the door that
// CREATES an artifacts row, so a row that already carries the glyph must
// still be removable by its own token. The fixture plants one the only way
// the state is reachable — a crafted dump text loaded through §8.5's own
// door, the convention internal/verify/r17_test.go states — because a raw
// SQL insert would test the state against a route the rule says it does not
// arrive by.
//
// The test lives in the EXTERNAL test package: internal/load imports
// internal/verb, so the in-package tests cannot reach the loader.

// legacyGlyphRelpath is the anchor the crafted dump replaces and the token
// the unlink under test names. The glyph is written from an escape-free
// literal; both refused glyphs are printable ASCII.
const (
	legacySeedRelpath   = "zz-legacy.md"
	legacyGlyphRelpath  = "<b>zz-legacy.md"
	legacyInstanceDir   = ".selftracked"
	legacyDatabaseFile  = "db.sqlite"
	legacyArtifactClass = "zzclass"
	legacyEpicSlug      = "zz-epic"
)

// legacySeed is the lawful tracker the crafted dump is derived from: an
// ephemeral class (so no file need exist on disk), one epic, one artifact and
// the epic→artifact link the unlink removes.
var legacySeed = []string{
	`INSERT INTO path_dictionary (class, scope, root, ephemeral) ` +
		`VALUES ('` + legacyArtifactClass + `', '', 'work/zz', 1)`,
	`INSERT INTO epics (slug, goal, status, created_at) ` +
		`VALUES ('` + legacyEpicSlug + `', 'a lawful goal', 'ACTIVE', '2026-01-01T00:00:00Z')`,
	`INSERT INTO artifacts (class, scope, relpath) ` +
		`VALUES ('` + legacyArtifactClass + `', '', '` + legacySeedRelpath + `')`,
	`INSERT INTO epic_artifacts (epic, artifact, role) ` +
		`VALUES ('` + legacyEpicSlug + `', 1, 'evidence')`,
}

func TestUnlinkStillRemovesAGlyphBearingLegacyRow(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	inst := filepath.Join(dir, legacyInstanceDir)
	if err := os.MkdirAll(inst, 0o750); err != nil {
		t.Fatal(err)
	}

	text := legacySeedDump(t, inst)
	if !strings.Contains(string(text), legacySeedRelpath) {
		t.Fatalf("the fixture anchor %q is not in the serialized dump", legacySeedRelpath)
	}
	crafted := restampedDump(strings.ReplaceAll(string(text), legacySeedRelpath, legacyGlyphRelpath))

	parsed, err := load.Parse([]byte(crafted))
	if err != nil {
		t.Fatalf("the crafted dump must PARSE: %v", err)
	}
	built, err := load.Build(context.Background(), inst, parsed)
	if err != nil {
		t.Fatalf("the crafted dump must LOAD (plain load, no --force): %v", err)
	}
	if err := os.Rename(built, filepath.Join(inst, legacyDatabaseFile)); err != nil {
		t.Fatal(err)
	}
	regenLegacy(t, inst)

	tok := legacyArtifactClass + ":" + legacyGlyphRelpath
	if n := legacyLinkCount(t, inst); n != 1 {
		t.Fatalf("the fixture must seat exactly one link, got %d", n)
	}

	env := &cli.Env{Stdout: io.Discard, Stderr: io.Discard}
	if err := runUnlink(env, "epic:"+legacyEpicSlug, tok); err != nil {
		t.Fatalf("unlink of a legacy glyph-bearing row must exit 0: %v", err)
	}
	if n := legacyLinkCount(t, inst); n != 0 {
		t.Fatalf("the link survived the unlink: %d row(s) left", n)
	}
}

// runUnlink drives the catalog entry rather than the unexported function, the
// external test package having no other reach into the verb.
func runUnlink(env *cli.Env, target, artifact string) error {
	for _, v := range verb.ArtifactVerbs() {
		if v.Name != "unlink" {
			continue
		}

		return v.Subs[0].Run(env, []string{target, artifact}, flag.NewFlagSet("unlink", flag.ContinueOnError))
	}

	panic("the artifact catalog no longer registers unlink")
}

// legacySeedDump creates the instance database, seeds it and returns the
// serializer's own output — a hand-written dump would carry a byte-equal DDL
// block and rot the day the schema moves.
func legacySeedDump(t *testing.T, inst string) []byte {
	t.Helper()

	db, err := schema.Open(filepath.Join(inst, legacyDatabaseFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range legacySeed {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatalf("seed %q: %v", stmt, err)
		}
	}
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}

	return text
}

// regenLegacy rewrites the tracked pair from what landed, so §8.4's
// divergence guard sees the dump the database actually holds.
func regenLegacy(t *testing.T, inst string) {
	t.Helper()

	db, err := schema.Open(filepath.Join(inst, legacyDatabaseFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := dump.WriteFiles(inst, text); err != nil {
		t.Fatal(err)
	}
}

func legacyLinkCount(t *testing.T, inst string) int {
	t.Helper()

	db, err := schema.OpenRead(filepath.Join(inst, legacyDatabaseFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM epic_artifacts`).Scan(&n); err != nil {
		t.Fatal(err)
	}

	return n
}
