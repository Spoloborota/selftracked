package verb

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// roleCheck reads one link table's role vocabulary out of the DDL: the
// column declaration through the closing parenthesis of the `IN` list.
var roleCheck = regexp.MustCompile(`role TEXT NOT NULL CHECK \(role IN\s*\(([^)]*)\)`)

// roleToken is one quoted role inside that list.
var roleToken = regexp.MustCompile(`'([^']*)'`)

// linkTables is how many tables carry the role vocabulary: task_artifacts
// and epic_artifacts (§5.8). A third would need a third caller of
// checkLinkRole, so the count is asserted rather than assumed.
const linkTables = 2

// TestLinkRolesMatchTheSchema keeps `linkRoles` honest against ddl.sql.
// The list exists so a refusal can NAME the vocabulary (task #113), and a
// restated vocabulary is one that can drift: a role added to the CHECK and
// not here would be refused by a door the schema admits, and one removed
// from the CHECK and not here would be offered by a door the schema refuses
// — the second failing with the raw abort the composed refusal replaced.
func TestLinkRolesMatchTheSchema(t *testing.T) {
	matches := roleCheck.FindAllStringSubmatch(schema.DDL(), -1)
	if len(matches) != linkTables {
		t.Fatalf("ddl.sql declares %d role vocabularies, want %d", len(matches), linkTables)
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
	const tail = "-payload"
	long := strings.Repeat("z", 200) + tail
	cut := func(s string) string { return string([]rune(s)[:editPrefix]) + "…" }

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
			err := tc.body()
			if err == nil {
				t.Fatal("the call must be refused")
			}
			msg := err.Error()
			if !strings.Contains(msg, tc.want) {
				t.Fatalf("message must read %q, got %q", tc.want, msg)
			}
			if strings.Contains(msg, tail) {
				t.Fatalf("the bound must drop the payload tail, got %q", msg)
			}
			if strings.Contains(msg, strings.Repeat("z", editPrefix+1)) {
				t.Fatalf("the echo exceeds the %d-rune bound: %q", editPrefix, msg)
			}
		})
	}
}
