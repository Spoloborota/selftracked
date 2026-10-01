package verb

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// roleCheck reads one link table's role vocabulary out of the DDL: the
// column declaration through the closing parenthesis of the `IN` list.
var roleCheck = regexp.MustCompile(`role TEXT NOT NULL CHECK \(role IN\s*\(([^)]*)\)`)

// roleToken is one quoted role inside that list.
var roleToken = regexp.MustCompile(`'([^']*)'`)

// linkTables is how many tables carry the role vocabulary: task_artifacts,
// epic_artifacts and — since schema v3, amendment
// `stories-link-their-artifacts` — story_artifacts (§5.8). The count is
// asserted rather than assumed, so a fourth is noticed here.
const linkTables = 3

// linkReaders names every place that enumerates the link tables by hand,
// each selecting differently (owner status, role, reference spelling, column
// list). A missed one fails silently, so the count check above prints this
// list when a fourth table appears, as the checklist of the places that
// table needs an arm in.
var linkReaders = []string{
	"sideOf (internal/verb/artifacts.go): link, unlink, show's forward lines for a task, an epic and a story," +
		" and epic show's per-story artifact lines",
	"epicLinkLines (internal/verb/artifacts.go): epic show's own artifacts section, read by epicShowFull" +
		" (internal/verb/epics.go) directly rather than through sideOf",
	"liveHomeCount (internal/verb/artifacts.go): link archive's live-home guard",
	"activeArtifactPaths (internal/verb/stale.go): stale and prime's stale[]",
	"showArtifact (internal/verb/tasks_show.go): show <artifact>'s reverse lookup",
	"r13 (internal/verify/rules_fs.go): the homes of a task with no epic only, by the spec — confirm it stays so",
	"textScans (internal/rules/r17.go): R17's scan of every stored text column, one entry per link table",
	"tables (internal/dump/serialize.go): the dump's table list, its column lists and row order",
	"expectedColumns (internal/load/parse.go): the loader's whitelist of each table's columns",
}

// TestLinkRolesMatchTheSchema keeps `linkRoles` honest against ddl.sql.
// The list exists so a refusal can NAME the vocabulary (task #113), and a
// restated vocabulary is one that can drift: a role added to the CHECK and
// not here would be refused by a door the schema admits, and one removed
// from the CHECK and not here would be offered by a door the schema refuses
// — the second failing with the raw abort the composed refusal replaced.
func TestLinkRolesMatchTheSchema(t *testing.T) {
	matches := roleCheck.FindAllStringSubmatch(schema.DDL(), -1)
	if len(matches) != linkTables {
		t.Fatalf("ddl.sql declares %d role vocabularies, want %d; a new link table needs its arm in:\n  %s",
			len(matches), linkTables, strings.Join(linkReaders, "\n  "))
	}
	for i, m := range matches {
		var got []string
		for _, tok := range roleToken.FindAllStringSubmatch(m[1], -1) {
			got = append(got, tok[1])
		}
		if !slices.Equal(got, linkRoles) {
			t.Errorf("link table %d: ddl.sql has %v, linkRoles has %v", i, got, linkRoles)
		}
	}
}

// TestLinkPathRefusalsBoundTheValuesTheyEcho covers the artifact door's three
// PRE-EXISTING raw echoes — the ones that predate the constraint class's
// composed messages and were therefore never covered by TC-REG-19's bound
// legs. Each pastes a caller-supplied value into a diagnostic another agent
// reads: the relpath and the class of the two containment refusals, and the
// whole resolved path of the not-found one.
//
// `bounded` is the whole fix; the QUOTING is deliberately left as it was. The
// two containment refusals already rode `%q`, and `file not found:` prints
// its path unquoted the way §6.3's example shows — a refusal's shape is what
// the operator greps for, and this landing changes what it can carry, not
// how it reads.
func TestLinkPathRefusalsBoundTheValuesTheyEcho(t *testing.T) {
	long := strings.Repeat("z", 200) + echoPayloadTail
	cut := boundedCut

	// The symlink leg needs a real escape on disk: a file OUTSIDE the root
	// that a name inside it points at. The lexical checks alone admit it,
	// which is why the layer exists.
	dir := t.TempDir()
	t.Chdir(dir)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "linkroot"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "x.md"), filepath.Join(dir, "linkroot", "x.md")); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name string
		body func() error
		want string
	}{{
		name: "an escaping relpath bounds the relpath and the class",
		body: func() error {
			_, err := containedPath(ref.Ref{Class: long, Rel: "../" + long}, "linkroot", 0)

			return err
		},
		want: `"` + cut("../"+long) + `" escapes the ` + cut(long) + " root",
	}, {
		name: "a missing file bounds the resolved path",
		body: func() error {
			return realFileUnderRoot(ref.Ref{Class: "run", Rel: "absent.md"}, long, "absent.md")
		},
		want: "file not found: " + cut(long+"/absent.md"),
	}, {
		name: "a symlink escape bounds the class",
		body: func() error {
			return realFileUnderRoot(ref.Ref{Class: long, Rel: "x.md"}, "linkroot", "x.md")
		},
		want: `"x.md" resolves outside the ` + cut(long) + " root",
	}} {
		t.Run(tc.name, func(t *testing.T) {
			assertBoundedEcho(t, tc.body(), tc.want)
		})
	}
}

// echoPayloadTail rides at the END of every over-long value these tests feed
// a refusal: it sits past the bound, so its presence in a message is proof
// the value arrived whole.
const echoPayloadTail = "-payload"

// boundedCut spells `bounded`'s output for an over-long value independently
// of the function under test: a test that called `bounded` to compute its own
// expectation would pass against any bound at all, including none.
func boundedCut(s string) string { return string([]rune(s)[:editPrefix]) + "…" }

// assertBoundedEcho is the shared oracle of both echo tests: the refusal
// happened, it reads the way the message shape says it does, and the echoed
// value arrived cut — asserted twice over, by the absence of the payload tail
// (which sits past the bound) and by the absence of a run of filler longer
// than the bound itself.
func assertBoundedEcho(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatal("the call must be refused")
	}
	msg := err.Error()
	if !strings.Contains(msg, want) {
		t.Fatalf("message must read %q, got %q", want, msg)
	}
	if strings.Contains(msg, echoPayloadTail) {
		t.Fatalf("the bound must drop the payload tail, got %q", msg)
	}
	if strings.Contains(msg, strings.Repeat("z", editPrefix+1)) {
		t.Fatalf("the echo exceeds the %d-rune bound: %q", editPrefix, msg)
	}
}

// TestLinkDoorRefusalsBoundTheirRemainingEchoes covers the link door's LAST
// unbounded caller echoes (task #160), the residue left when #155's landing
// bounded the path-facing three above: the two `linkTarget` usage refusals,
// the dictionary miss `ensureArtifact` raises, the artifact miss
// `lookupArtifactID` raises, and the pair `unlink` reports as unlinked.
//
// Same discipline, same reason as every earlier application of it (#112,
// #113, #155): each of these messages pastes a value that arrived in argv
// into a diagnostic another agent reads, and an unresolvable reference is
// exactly the call an arbitrary payload arrives on. The QUOTING is left as
// each message already had it — `%q` where it quoted, bare where it did not —
// because a refusal's shape is what an operator greps for.
//
// The legs are not all pure: two need a transaction to reach the query whose
// miss composes the message, and `unlink`'s needs a whole instance, because
// its refusal is raised on the rows-affected reading inside the write
// closure. They are driven at the level where the message is composed rather
// than through a fixture, so a leg that stopped being reachable fails here
// rather than silently passing.
func TestLinkDoorRefusalsBoundTheirRemainingEchoes(t *testing.T) {
	long := strings.Repeat("z", 200) + echoPayloadTail

	// The unparseable-target refusal is the one leg the blanket oracle cannot
	// judge: its message ends in the PARSE error, and `ref.Parse` quotes the
	// offending token itself. Bounding that quotation belongs to package
	// `ref`, whose every caller — `show`, `edit`, `taskID` — inherits it, and
	// is not this landing's subject; what is asserted here is the caller's own
	// operand, which the bound's ellipsis makes unambiguous (the raw echo
	// below it never carries one).
	t.Run("an unparseable target bounds the operand the door supplies", func(t *testing.T) {
		_, err := linkTarget(long)
		if err == nil {
			t.Fatal("the call must be refused")
		}
		if want := `"` + boundedCut(long) + `" is not a linkable target`; !strings.Contains(err.Error(), want) {
			t.Fatalf("message must read %q, got %q", want, err.Error())
		}
	})

	t.Run("a target of the wrong kind bounds the token", func(t *testing.T) {
		tok := "run:" + long + ".txt"
		_, err := linkTarget(tok)
		assertBoundedEcho(t, err,
			"links attach to tasks, epics or stories; \""+boundedCut(tok)+"\" is none of them")
	})

	t.Run("an unregistered class bounds the class and the scope", func(t *testing.T) {
		// The seeded epic is beside the point here; freshEpicDB is simply the
		// package's fresh-schema helper.
		db := freshEpicDB(t)
		err := inTx(t, db, func(tx *sql.Tx) error {
			_, err := ensureArtifact(context.Background(), tx, ref.Ref{Class: long, Scope: long, Rel: "x.md"}, "")

			return err
		})
		assertBoundedEcho(t, err,
			`no registered root for class "`+boundedCut(long)+`" scope "`+boundedCut(long)+`"`)
	})

	t.Run("an absent artifact bounds the reference", func(t *testing.T) {
		db := freshEpicDB(t)
		art := ref.Ref{Kind: ref.Artifact, Class: "run", Rel: long + ".md"}
		err := inTx(t, db, func(tx *sql.Tx) error {
			_, err := lookupArtifactID(context.Background(), tx, art)

			return err
		})
		assertBoundedEcho(t, err, "no artifact "+boundedCut(pos0(art)))
	})

	t.Run("an absent link bounds both sides of the pair", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		seedInstance(t, dir)
		env := &cli.Env{Stdout: io.Discard, Stderr: io.Discard}
		// One ephemeral class and one task, so the artifact row exists and the
		// refusal under test is the missing LINK rather than a missing side.
		if err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
			for _, q := range []string{
				`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES ('run','','work/runs',1)`,
				`INSERT INTO tasks (title, created_at, updated_at) VALUES ('t','d','d')`,
			} {
				if _, err := tx.ExecContext(context.Background(), q); err != nil {
					return nil, fmt.Errorf("seed: %w", err)
				}
			}

			return []Event{{Entity: "#1", Event: evCreate, Detail: "t"}}, nil
		}); err != nil {
			t.Fatalf("seed: %v", err)
		}
		artTok := "run:" + long + ".txt"
		if err := linkArtifact(env, "#1", artTok, roleRun, ""); err != nil {
			t.Fatalf("link: %v", err)
		}
		// The artifact exists and the epic side carries no link to it, which
		// is the rows-affected zero the message reports.
		err := unlinkArtifact(env, "epic:"+long, artTok)
		assertBoundedEcho(t, err,
			"no link between "+boundedCut("epic:"+long)+" and "+boundedCut(artTok))
	})
}
