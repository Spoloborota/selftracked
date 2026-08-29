package verb

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// statusEnumCheck reads a status column's allow-list out of one table's DDL:
// the clause through the closing parenthesis of its IN list.
var statusEnumCheck = regexp.MustCompile(`CHECK \(status IN \(([^)]*)\)`)

// statusEnumToken is one quoted status inside such a list.
var statusEnumToken = regexp.MustCompile(`'([^']*)'`)

// TestStatusVocabulariesMatchTheSchema ties the three printable status
// vocabularies to the three enum CHECKs they restate (task #28, amendment
// `three-doors-compose-the-refusal-the-driver-used-to-print`).
//
// Each vocabulary exists so an import pre-check can refuse a value the
// column cannot hold AND print the domain it does hold. That makes the
// constant and the CHECK two statements of one domain in two languages: a
// status added to a CHECK and not here would be refused by a door the
// schema admits, and one removed from a CHECK and not here would be
// advertised by a refusal as legal and then aborted by the INSERT — the
// driver's text back at the door this change composed. It is the same tie
// TestParkableStatusesMatchTheSchema keeps for `parkableStatuses`, and it
// is the check a future §5 edit would otherwise break unnoticed.
//
// The order is asserted with the membership, and deliberately: the refusals
// PRINT these slices, so the schema's declaration order is what the caller
// reads, and a silent reordering would move a shipped message.
//
// Each table's DDL is cut out by name rather than the CHECKs being matched
// positionally, so a new status column elsewhere in §5 cannot silently
// re-pair the three assertions.
func TestStatusVocabulariesMatchTheSchema(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		table string
		want  []string
	}{
		{"epics", epicStatusVocabulary},
		{"tasks", statusVocabulary},
		{"stories", rules.StoryStatuses()},
	} {
		matches := statusEnumCheck.FindAllStringSubmatch(tableDDL(t, c.table), -1)
		if len(matches) != 1 {
			t.Fatalf("%s: ddl.sql declares %d status enum CHECKs, want exactly 1", c.table, len(matches))
		}

		toks := statusEnumToken.FindAllStringSubmatch(matches[0][1], -1)
		got := make([]string, 0, len(toks))
		for _, tok := range toks {
			got = append(got, tok[1])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: ddl.sql admits %v, the vocabulary has %v", c.table, got, c.want)
		}
	}
}

// tableDDL returns the DDL text from one CREATE TABLE statement up to the
// next one, which is the whole of that table's column and CHECK list.
func tableDDL(t *testing.T, table string) string {
	t.Helper()

	ddl := schema.DDL()
	head := "CREATE TABLE " + table + " ("
	start := strings.Index(ddl, head)
	if start < 0 {
		t.Fatalf("ddl.sql declares no table %q", table)
	}
	rest := ddl[start+len(head):]
	if next := strings.Index(rest, "CREATE TABLE "); next >= 0 {
		rest = rest[:next]
	}

	return rest
}
