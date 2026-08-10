package verb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/pathroot"
)

// FuzzPathRootDoors fuzzes §5.2's bound on `path_dictionary.root` over the
// three doors that write the column — `paths set`, `paths move` and
// `import` — which §16's mandate covers as the boundary they are. The
// amendment `path-roots-are-bounded-to-the-repository` was filed because the
// three doors applied three different amounts of validation to one column;
// the property worth generative pressure is therefore not "the validator is
// right" but "the three doors answer the same question", which no single
// door's unit test can state.
//
// The seed corpus is the design's seed family TC-PATH-23 — absolute forms,
// `..` segments, `.`, empty, whitespace, trailing separators, control
// characters — plus the accepted side of the bound, without which a
// validator that refused everything would satisfy the refusal half.
//
// The invariant is re-derived from the stored value, never from the door's
// own verdict: whatever the dictionary ends up holding must be in bound and
// cleaned, whatever is refused must be refused by all three doors alike at
// exit 1, and no refusal may echo its input unbounded or raw.
func FuzzPathRootDoors(f *testing.F) {
	for _, seed := range pathRootSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, root string) {
		pathRootDoorInvariant(t, root)
	})
}

// TestPathRootDoorSeedCorpus is the pinned deterministic instance of the
// seed family (the acceptance wiring of
// docs/v0-refactoring-testing-spec.md §5: a `fuzz` case collapses to one
// pass/fail through a named scenario, while the generative run around it
// stays outside the manifest's inversion logic). The subtest carries the
// case id.
func TestPathRootDoorSeedCorpus(t *testing.T) {
	t.Run("TC-PATH-23", func(t *testing.T) {
		for i, seed := range pathRootSeeds() {
			pathRootDoorInvariant(t, seed)
			if t.Failed() {
				t.Fatalf("seed %d (%q) failed the doors' invariant", i, seed)
			}
		}
	})
}

// pathRootSeeds is the TC-PATH-23 family: the root value domain at the
// three writing doors. Every group the design names is present, and the
// accepted side rides along so the invariant can fail in both directions.
func pathRootSeeds() []string {
	return []string{
		// Absolute forms.
		"/var/tmp/notes", "/", "//srv/share", "/a/../b", "/../etc", "/.",
		// `..` segments.
		"..", "../outside", "../../etc/passwd", "docs/../..",
		"a/b/../../../c", "docs/research/../../..",
		// The bare `.`, and the spellings that clean to it.
		".", "./", "docs/..", "./.", "a/..",
		// Empty.
		"",
		// Whitespace.
		" ", "   ", " docs/research", "docs/research ", "docs/ /research",
		// Trailing separators.
		"docs/research/", "docs/research//", "work/", "/var/tmp/",
		// Control characters (the §8.1 gate, which shares this door).
		"docs/\x00bad", "docs/\x1bbad", "\x7f", "docs/research\n",
		"\x01/../outside",
		// A long out-of-bound root: the refusal must clip what it echoes.
		"/" + strings.Repeat("A", 200),
		// A multi-byte rune astride the clip boundary, so clipping by rune
		// rather than by byte is exercised (written as an escape: the
		// repository's sources stay ASCII).
		"/" + strings.Repeat("\u00e9", 40),
		// The accepted side of the bound.
		"docs/research", "work", "a/b/c", "docs/./research",
		"docs/research/../notes", "x",
	}
}

// pathRootDoorInvariant drives one root value through all three writing
// doors on a fresh instance and re-derives the bound from what each door
// left behind.
func pathRootDoorInvariant(t *testing.T, raw string) {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	env := &cli.Env{Stdout: &nopWriter{}, Stderr: &nopWriter{}}

	// `paths move` needs an incumbent row, and registering it also proves
	// the harness itself can write the column.
	if err := pathsSet(env, []string{"incumbent", "work/incumbent"}, false, ""); err != nil {
		t.Fatalf("harness: registering the incumbent root: %v", err)
	}

	// Evaluated as statements, in a fixed order: `paths move` must run
	// against a row that already exists, and the read-backs below name the
	// class each door wrote.
	setErr := pathsSet(env, []string{"viaset", raw}, false, "")
	moveErr := pathsMove(env, []string{"incumbent", raw}, false)
	importErr := importPathRow(t, "viaimport", raw)

	checkRootRefusal(t, "paths set", raw, setErr)
	checkRootRefusal(t, "paths move", raw, moveErr)
	checkRootRefusal(t, "import", raw, importErr)

	// The three doors must agree: a value one accepts and another refuses
	// is exactly the divergence the amendment was filed against.
	if (setErr == nil) != (moveErr == nil) || (setErr == nil) != (importErr == nil) {
		t.Fatalf("the doors disagree about root %q: set=%v move=%v import=%v",
			raw, setErr, moveErr, importErr)
	}

	// Whatever reached the dictionary must satisfy the bound, whichever
	// door put it there; a refused door must have left its row as it was.
	assertStored(t, "paths set", raw, storedRoot(t, "viaset"), setErr == nil, "")
	assertStored(t, "import", raw, storedRoot(t, "viaimport"), importErr == nil, "")
	assertStored(t, "paths move", raw, storedRoot(t, "incumbent"), moveErr == nil, "work/incumbent")
}

// assertStored re-derives §5.2's bound from the row a door left behind.
// `unchanged` is what the row held before the door ran: the empty string
// where the door would have created it, the incumbent root where it would
// have re-rooted an existing one.
func assertStored(t *testing.T, door, raw, stored string, accepted bool, unchanged string) {
	t.Helper()

	if !accepted {
		if stored != unchanged {
			t.Fatalf("%s refused root %q yet left %q in the dictionary; want %q",
				door, raw, stored, unchanged)
		}

		return
	}
	if err := pathroot.Bound(stored); err != nil {
		t.Fatalf("%s stored an out-of-bound root %q for %q: %v", door, stored, raw, err)
	}
	if want := pathroot.Clean(raw); stored != want {
		t.Fatalf("%s stored %q for %q; want the cleaned form %q", door, stored, raw, want)
	}
	for _, r := range stored {
		if r < 0x20 || r == 0x7f {
			t.Fatalf("%s stored a control character in %q", door, stored)
		}
	}
}

// checkRootRefusal asserts the shape of a door's refusal: exit 1 with a
// code, and an echo that is bounded and never carries a raw control byte —
// `import` reaches these doors with a corpus-supplied value, so the
// diagnostic is a boundary of its own.
func checkRootRefusal(t *testing.T, door, raw string, err error) {
	t.Helper()

	if err == nil {
		if bound := pathroot.Bound(raw); bound != nil {
			t.Fatalf("%s accepted the out-of-bound root %q (%v)", door, raw, bound)
		}

		return
	}
	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("%s refused root %q with a non-coded error: %v", door, raw, err)
	}
	if coded.Status != refusal {
		t.Fatalf("%s refused root %q with status %d; want %d", door, raw, coded.Status, refusal)
	}
	if coded.Code != "containment" && coded.Code != "control-chars" {
		t.Fatalf("%s refused root %q with code %q", door, raw, coded.Code)
	}
	// The clip bound is 30 runes; the rest of the message is fixed prose.
	const maxMessage = 220
	if utf8.RuneCountInString(coded.Message) > maxMessage {
		t.Fatalf("%s echoed %d runes for root %q; the message must be bounded",
			door, utf8.RuneCountInString(coded.Message), raw)
	}
	for _, r := range coded.Message {
		if r < 0x20 || r == 0x7f {
			t.Fatalf("%s echoed a raw control character for root %q: %q", door, raw, coded.Message)
		}
	}
	if !utf8.ValidString(coded.Message) {
		t.Fatalf("%s produced an invalid-UTF-8 message for root %q", door, raw)
	}
}

// importPathRow drives the `import` door's path insertion — the function
// that writes the column, reached through the same Write pipeline the verb
// uses, so the corpus reader is the only thing left out.
func importPathRow(t *testing.T, class, root string) error {
	t.Helper()

	im := &importer{moment: "2026-08-10T00:00:00Z"}

	return Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		if err := im.insertPaths(context.Background(), tx, []pathRow{{Class: class, Root: root}}); err != nil {
			return nil, err
		}

		return []Event{{Entity: class, Event: evPaths, Detail: "import"}}, nil
	})
}

// storedRoot reads back what the dictionary holds for a class, or "" when
// no row was written.
func storedRoot(t *testing.T, class string) string {
	t.Helper()

	var root string
	err := Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		row := db.QueryRowContext(ctx,
			`SELECT root FROM path_dictionary WHERE class = ? AND scope = ''`, class)
		if scanErr := row.Scan(&root); scanErr != nil && !errors.Is(scanErr, sql.ErrNoRows) {
			return fmt.Errorf("read back %s: %w", class, scanErr)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("reading back the %s root: %v", class, err)
	}

	return root
}

// TestPathRootRefusalNamesTheShape pins the three refusal shapes §5.2
// enumerates against the message each produces, so a future edit cannot
// collapse them into one undifferentiated "bad root".
func TestPathRootRefusalNamesTheShape(t *testing.T) {
	for _, tc := range []struct{ root, want string }{
		{"/var/tmp/notes", "is absolute"},
		{"../outside", "escapes the repository"},
		{".", "is the repository itself"},
		{"", "is the repository itself"},
	} {
		t.Run(strconv.Quote(tc.root), func(t *testing.T) {
			_, err := boundRoot(tc.root)
			if err == nil {
				t.Fatalf("root %q was accepted", tc.root)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("root %q refused with %q; want it to name %q", tc.root, err, tc.want)
			}
		})
	}
}
