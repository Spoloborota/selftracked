package verb

import (
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// TC-ART-49 (#208): §4 refuses the two glyphs §11.1 escapes — U+003C and
// U+0026 — in an artifact class, scope and relpath, at the door that CREATES
// an artifacts row.
//
// The matrix is 2 x 3 and every cell is its own case: a single token carrying
// the glyph in all three fields passes against an implementation that checks
// one field, and a half matrix passes against one that checks one glyph per
// field. The regression control rides in the same test, because without it a
// predicate that refuses everything satisfies the six.

// glyphRowCounts reads the two tables a refused door must leave alone. The
// connection is opened and closed per call, so no read handle is held across
// the write the next case attempts.
func glyphRowCounts(t *testing.T) (int, int) {
	t.Helper()

	var artifacts, events int
	db, err := schema.OpenRead(filepath.Join(instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, q := range []struct {
		query string
		into  *int
	}{
		{`SELECT COUNT(*) FROM artifacts`, &artifacts},
		{`SELECT COUNT(*) FROM events`, &events},
	} {
		if err := db.QueryRowContext(t.Context(), q.query).Scan(q.into); err != nil {
			t.Fatal(err)
		}
	}

	return artifacts, events
}

// seedGlyphDoor stands up an instance with one ephemeral class and one epic:
// the class is existence-exempt (§6.2), so the control leg is about the token
// and not about a file on disk.
func seedGlyphDoor(t *testing.T) *cli.Env {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: io.Discard, Stderr: io.Discard}
	if err := pathsSet(env, []string{"run", "work/runs"}, true, ""); err != nil {
		t.Fatalf("paths set: %v", err)
	}
	if err := epicCreate(env, "e", "a goal"); err != nil {
		t.Fatalf("epic create: %v", err)
	}

	return env
}

func TestLinkRefusesTheGlyphsTheProjectionEscapes(t *testing.T) {
	env := seedGlyphDoor(t)
	artifactsBefore, eventsBefore := glyphRowCounts(t)

	for _, tc := range []struct {
		name string
		tok  string
		want string
	}{{
		name: "a tag-shaped relpath",
		tok:  "run:<b>evil.md",
		want: `the relpath "<b>evil.md" contains "<"`,
	}, {
		name: "an entity-shaped relpath",
		tok:  "run:a&amp.md",
		want: `the relpath "a&amp.md" contains "&"`,
	}, {
		name: "a tag-shaped class",
		tok:  "a<b:f.md",
		want: `the class "a<b" contains "<"`,
	}, {
		name: "an entity-shaped class",
		tok:  "a&b:f.md",
		want: `the class "a&b" contains "&"`,
	}, {
		name: "a tag-shaped scope",
		tok:  "run@c<d:f.md",
		want: `the scope "c<d" contains "<"`,
	}, {
		name: "an entity-shaped scope",
		tok:  "run@c&d:f.md",
		want: `the scope "c&d" contains "&"`,
	}} {
		t.Run(tc.name, func(t *testing.T) {
			err := linkArtifact(env, "epic:e", tc.tok, "evidence", "")
			if err == nil {
				t.Fatalf("link %q must be refused", tc.tok)
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) {
				t.Fatalf("the refusal must be a coded one, got %T: %v", err, err)
			}
			if coded.Code != "usage" || coded.Status != refusal {
				t.Errorf("the refusal is code %q status %v, want usage and a refusal",
					coded.Code, coded.Status)
			}
			if !strings.Contains(coded.Message, tc.want) {
				t.Errorf("the refusal must name the field carrying the glyph: got %q, want %q",
					coded.Message, tc.want)
			}
			// The door runs ahead of the write transaction, so a refusal
			// that nonetheless left a trail would mean the check landed
			// BELOW the door — the one placement mistake this asserts on.
			artifacts, events := glyphRowCounts(t)
			if artifacts != artifactsBefore || events != eventsBefore {
				t.Errorf("a refused link wrote rows: artifacts %d->%d, events %d->%d",
					artifactsBefore, artifacts, eventsBefore, events)
			}
		})
	}

	t.Run("the regression control still links", func(t *testing.T) {
		if err := linkArtifact(env, "epic:e", "run:notes.md", "evidence", ""); err != nil {
			t.Fatalf("a plain dotted relpath must still link: %v", err)
		}
		artifacts, events := glyphRowCounts(t)
		if artifacts != artifactsBefore+1 {
			t.Errorf("the control inserted %d artifacts row(s), want 1", artifacts-artifactsBefore)
		}
		if events <= eventsBefore {
			t.Error("the control must write its events row")
		}
	})
}

// TestTheResolvingArtifactVerbsStillParseAGlyphBearingToken pins the single
// call site. The refusal sits on linkArtifact alone; unlink, link archive and
// link unarchive share artifactRef with it and must get PAST the parse, so a
// row already carrying a glyph stays removable and archivable by its own
// token. An implementation that seated the check in artifactBounds fails
// here: the refusal these three meet is the row-resolution one, never the
// glyph one and never a usage code.
func TestTheResolvingArtifactVerbsStillParseAGlyphBearingToken(t *testing.T) {
	env := seedGlyphDoor(t)
	const tok = "run:<b>absent.md"

	for _, tc := range []struct {
		name string
		body func() error
	}{
		{"unlink", func() error { return unlinkArtifact(env, "epic:e", tok) }},
		{"link archive", func() error { return archiveArtifact(env, tok, true, false) }},
		{"link unarchive", func() error { return archiveArtifact(env, tok, false, false) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.body()
			if err == nil {
				t.Fatal("no such row exists, so the verb must refuse")
			}
			var coded *cli.CodedError
			if !errors.As(err, &coded) {
				t.Fatalf("the refusal must be a coded one, got %T: %v", err, err)
			}
			if coded.Code != "not-found" {
				t.Errorf("the refusal is code %q, want not-found: %s", coded.Code, coded.Message)
			}
			if strings.Contains(coded.Message, "§4 refuses") {
				t.Errorf("this door must not carry the glyph refusal: %s", coded.Message)
			}
		})
	}
}
