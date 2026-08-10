package verb

import (
	"regexp"
	"slices"
	"testing"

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
