// S8-B: the completeness half of §16's "a red fixture per V-rule and per
// schema gate". The rule half was itself a hand-kept list until task #50
// mechanized it the same way (internal/verify's declaredRules), this file's
// schema half having been the first of the two to read its artifact. The
// schema half was a hand-kept list, and a hand-kept list is exactly where a
// gate added to ddl.sql without a fixture disappears — silently, because
// the suite that would have caught it is the one nobody extended.
//
// This file closes it from the artifact rather than from memory: it parses
// the compiled-in DDL, enumerates every CHECK constraint and every trigger
// it declares, and requires each to name a fixture that exists. Both
// directions are checked, because either alone is a half-gate — an
// unclaimed gate is a hole, and a claim naming a gate the DDL no longer
// declares is a fixture guarding nothing.
//
// SCOPE, stated rather than implied. The gates enumerated here are the two
// §5 calls "schema gates": CHECK constraints and triggers. The schema's
// other teeth — PRIMARY KEY / UNIQUE, foreign keys, the partial WIP index,
// STRICT typing and AUTOINCREMENT — are exercised by named cases in
// TestGates too, but they are not enumerable from the DDL as one flat list
// with one fixture each (a composite PK is one declaration and several
// refusals), so requiring a one-to-one map over them would buy a count, not
// a gate. They stay covered by their own cases and are deliberately outside
// this enumeration.

package schema_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// coverage is one declared gate and the fixture that shows it firing.
type coverage struct {
	// gate is the id declaredGates derives: "TRIGGER <name>" for a trigger,
	// "<table> CHECK <predicate>" for a CHECK, the predicate normalized to
	// single spaces. It is the DDL's own text rather than a nickname, so a
	// reworded constraint fails here and gets its fixture re-read instead of
	// silently inheriting one written for the old predicate.
	gate string
	// fixture is a subtest name: a gateCases() entry, or one of the three
	// transition-sweep constants.
	fixture string
}

// gateFixtures maps every gate the DDL declares onto its red fixture.
// Adding a CHECK or a trigger to ddl.sql means adding a row here AND a
// fixture, or TestEveryDeclaredGateHasARedFixture fails.
func gateFixtures() []coverage {
	return []coverage{
		// --- triggers: append-only and no-delete ---
		{gate: "TRIGGER worklog_no_update", fixture: "worklog-update-raises-abort"},
		{gate: "TRIGGER worklog_no_delete", fixture: "worklog-delete-raises-abort"},
		{gate: "TRIGGER events_no_update", fixture: "events-update-raises-abort"},
		{gate: "TRIGGER events_no_delete", fixture: "events-delete-raises-abort"},
		{gate: "TRIGGER tasks_no_delete", fixture: "tasks-delete-raises-abort"},
		{gate: "TRIGGER epics_no_delete", fixture: "epics-delete-raises-abort"},
		{gate: "TRIGGER stories_no_delete", fixture: "stories-delete-raises-abort"},
		{gate: "TRIGGER epic_criteria_no_delete", fixture: "epic_criteria-delete-raises-abort"},
		{gate: "TRIGGER artifacts_no_delete", fixture: "artifacts-delete-raises-abort"},
		{gate: "TRIGGER path_dictionary_no_delete", fixture: "path_dictionary-delete-raises-abort"},

		// --- triggers: the worklog ledger and the transition matrices ---
		{gate: "TRIGGER worklog_seq_contiguous", fixture: "worklog-insert-non-contiguous-seq-raises-abort"},
		// The sweeps drive every ordered status pair, which is what a
		// matrix trigger's fixture has to be: one illegal edge would leave
		// the other 29 unproven.
		{gate: "TRIGGER tasks_transition", fixture: tasksTransitionSweep},
		{gate: "TRIGGER stories_transition", fixture: storiesTransitionSweep},
		{gate: "TRIGGER epics_transition", fixture: epicsTransitionSweep},
		{gate: "TRIGGER tasks_inreview_exit_note", fixture: "tasks-inreview-exit-without-note-raises-abort"},
		{
			gate:    "TRIGGER epics_close_gate",
			fixture: "epics-close-fields-written-outside-epic-close-raises-abort",
		},

		// --- CHECK constraints, in the DDL's own declaration order ---
		{
			gate:    `path_dictionary CHECK (ephemeral IN (0,1))`,
			fixture: "path_dictionary-ephemeral-out-of-range-rejected",
		},
		{gate: `epics CHECK (goal <> '')`, fixture: "epics-empty-goal-rejected"},
		{
			gate:    `epics CHECK (status IN ('BACKLOG','ACTIVE','PAUSED','CLOSED','DISSOLVED'))`,
			fixture: "epics-status-enum-rejects-unknown-value",
		},
		{
			gate:    `epics CHECK ((close_sweep <> '') = (status = 'CLOSED'))`,
			fixture: "epics-close_sweep-status-mismatch-rejected",
		},
		{
			gate:    `epics CHECK (status NOT IN ('PAUSED','DISSOLVED') OR status_note <> '')`,
			fixture: "epics-paused-dissolved-without-note-rejected",
		},
		{gate: `epic_criteria CHECK (criterion <> '')`, fixture: "epic_criteria-empty-criterion-rejected"},
		{gate: `epic_criteria CHECK (met IN (0,1))`, fixture: "epic_criteria-met-out-of-range-rejected"},
		{
			gate:    `epic_criteria CHECK (met = 0 OR evidence <> '')`,
			fixture: "epic_criteria-met-without-evidence-rejected",
		},
		{gate: `tasks CHECK (title <> '')`, fixture: "tasks-empty-title-rejected"},
		{
			gate: `tasks CHECK (status IN ('OPEN','IN-REVIEW','NEEDS-TRIAGE','DONE','WONT-DO','DUPLICATE',` +
				`'LABEL'))`,
			fixture: "tasks-status-enum-rejects-unknown-value",
		},
		{
			gate:    `tasks CHECK ((status = 'DUPLICATE') = (dup_of IS NOT NULL))`,
			fixture: "tasks-duplicate-status-dup_of-mismatch-rejected",
		},
		{
			gate:    `tasks CHECK (status NOT IN ('DONE','WONT-DO') OR status_note <> '')`,
			fixture: "tasks-done-wontdo-without-note-rejected",
		},
		{gate: `tasks CHECK (dup_of IS NULL OR dup_of <> id)`, fixture: "tasks-self-referential-dup_of-rejected"},
		{
			gate:    `tasks CHECK (parked = '' OR status IN ('OPEN','NEEDS-TRIAGE'))`,
			fixture: "tasks-parked-on-illegal-status-rejected",
		},
		{gate: `tasks CHECK (story IS NULL OR epic IS NOT NULL)`, fixture: "tasks-story-without-epic-rejected"},
		{
			gate:    `task_links CHECK (type IN ('depends','relates','supersedes','duplicates'))`,
			fixture: "task_links-type-enum-rejects-unknown-value",
		},
		{gate: `task_links CHECK (from_task <> to_task)`, fixture: "task_links-self-link-rejected"},
		{gate: `stories CHECK (id GLOB 'S[0-9]*')`, fixture: "stories-id-format-rejects-non-matching"},
		{gate: `stories CHECK (title <> '')`, fixture: "stories-empty-title-rejected"},
		{
			gate:    `stories CHECK (status IN ('PLANNED','READY','BLOCKED','IN-PROGRESS','DONE','DISSOLVED'))`,
			fixture: "stories-status-enum-rejects-unknown-value",
		},
		{
			gate:    `stories CHECK (NOT (status = 'IN-PROGRESS' AND blocked <> ''))`,
			fixture: "stories-in-progress-with-blocked-text-rejected",
		},
		{
			gate:    `worklog CHECK (state IN ('IN-PROGRESS','DONE','BLOCKED-ON-OWNER','DISSOLVED'))`,
			fixture: "worklog-state-enum-rejects-unknown-value",
		},
		{gate: `artifacts CHECK (archived IN (0,1))`, fixture: "artifacts-archived-out-of-range-rejected"},
		{
			gate: `task_artifacts CHECK (role IN ('home','origin-research','evidence','grounding',` +
				`'decision-package','adr', 'workdir','output','report','run'))`,
			fixture: "task_artifacts-role-enum-rejects-unknown-value",
		},
		{
			gate: `epic_artifacts CHECK (role IN ('home','origin-research','evidence','grounding',` +
				`'decision-package','adr', 'workdir','output','report','run'))`,
			fixture: "epic_artifacts-role-enum-rejects-unknown-value",
		},
		{
			gate: `story_artifacts CHECK (role IN ('home','origin-research','evidence','grounding',` +
				`'decision-package','adr', 'workdir','output','report','run'))`,
			fixture: "story_artifacts-role-enum-rejects-unknown-value",
		},
		{
			gate: `events CHECK (event IN ('create','edit','set-status','reopen','park','unpark','rel','link',` +
				`'unlink', 'archive','unarchive','story','worklog','criteria','epic','paths','config', ` +
				`'import','gate-skip'))`,
			fixture: "events-event-enum-rejects-unknown-value",
		},
	}
}

func TestEveryDeclaredGateHasARedFixture(t *testing.T) {
	t.Parallel()

	declared := declaredGates(t)
	claimed := map[string]string{}
	for _, c := range gateFixtures() {
		if prev, dup := claimed[c.gate]; dup {
			t.Fatalf("gate %q is claimed twice (%q and %q)", c.gate, prev, c.fixture)
		}
		claimed[c.gate] = c.fixture
	}

	// The fixture names that exist: every red-fixture case, plus the three
	// transition sweeps, which live in their own test functions.
	sweeps := []string{tasksTransitionSweep, storiesTransitionSweep, epicsTransitionSweep}
	cases := gateCases()
	fixtures := make([]string, 0, len(sweeps)+len(cases))
	fixtures = append(fixtures, sweeps...)
	for _, tc := range cases {
		fixtures = append(fixtures, tc.name)
	}

	for _, gate := range declared {
		fixture, ok := claimed[gate]
		if !ok {
			t.Errorf("the DDL declares %q and no fixture claims it — add a red fixture and a gateFixtures row", gate)

			continue
		}
		if !slices.Contains(fixtures, fixture) {
			t.Errorf("gate %q names fixture %q, which no test declares", gate, fixture)
		}
	}
	for gate := range claimed {
		if !slices.Contains(declared, gate) {
			t.Errorf("gateFixtures claims %q, which the DDL does not declare — the constraint moved or was reworded", gate)
		}
	}

	// A count, so a parser that silently stopped finding gates cannot make
	// this test pass by having nothing to check.
	if len(declared) != len(claimed) {
		t.Errorf("the DDL declares %d gates and gateFixtures carries %d rows", len(declared), len(claimed))
	}
}

// TestDeclaredGatesParserSeesTheDDL guards the parser itself: the gate above
// is only evidence while declaredGates actually reads the schema, and a
// parser returning nothing would report perfect agreement with an empty map.
func TestDeclaredGatesParserSeesTheDDL(t *testing.T) {
	t.Parallel()

	declared := declaredGates(t)
	if len(declared) < 30 {
		t.Fatalf("declaredGates found %d gates; the DDL declares far more — the parser is broken", len(declared))
	}
	for _, want := range []string{
		"TRIGGER epics_close_gate",
		`tasks CHECK (dup_of IS NULL OR dup_of <> id)`,
	} {
		if !slices.Contains(declared, want) {
			t.Errorf("declaredGates did not find %q; got %v", want, declared)
		}
	}
}

// declaredGates enumerates the CHECK constraints and triggers the
// compiled-in DDL declares, in declaration order. It reads schema.DDL()
// rather than a live database for the reason schema.Objects does: a test
// that asked the database would be asking the thing it is checking.
func declaredGates(t *testing.T) []string {
	t.Helper()

	const (
		createTable   = "CREATE TABLE "
		createTrigger = "CREATE TRIGGER "
	)
	text := stripLineComments(schema.DDL())
	var out []string
	table := ""
	for i := 0; i < len(text); {
		switch {
		case strings.HasPrefix(text[i:], createTable):
			i += len(createTable)
			table = identifierAt(text, i)
		case strings.HasPrefix(text[i:], createTrigger):
			i += len(createTrigger)
			name := identifierAt(text, i)
			out = append(out, "TRIGGER "+name)
			// A trigger body is not a table declaration; a CHECK found
			// after this point without a new CREATE TABLE is a parser bug,
			// and the empty table name is what makes it say so.
			table = ""
		case isCheckKeyword(text, i):
			expr, end := checkExpression(t, text, i)
			if table == "" {
				t.Fatalf("a CHECK at offset %d belongs to no table declaration", i)
			}
			out = append(out, table+" CHECK "+expr)
			i = end
		default:
			i++
		}
	}

	return out
}

// stripLineComments removes `--` comments. The DDL carries no string
// literal holding a double dash, so the naive cut is exact here — and a
// literal that ever did would show up as a mangled gate id rather than as
// silence.
func stripLineComments(text string) string {
	var b strings.Builder
	for line := range strings.SplitSeq(text, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}

	return b.String()
}

// identifierAt reads the identifier starting at i.
func identifierAt(text string, i int) string {
	j := i
	for j < len(text) && (text[j] == '_' || isAlphanumeric(text[j])) {
		j++
	}

	return text[i:j]
}

func isAlphanumeric(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// isCheckKeyword reports whether the CHECK keyword starts at i — as a whole
// word, so a column named `check_state` is not one.
func isCheckKeyword(text string, i int) bool {
	if !strings.HasPrefix(text[i:], "CHECK") {
		return false
	}

	return i == 0 || (text[i-1] != '_' && !isAlphanumeric(text[i-1]))
}

// checkExpression returns the CHECK's parenthesized predicate, whitespace
// normalized to single spaces, and the offset just past it.
func checkExpression(t *testing.T, text string, i int) (string, int) {
	t.Helper()

	open := strings.IndexByte(text[i:], '(')
	if open < 0 {
		t.Fatalf("a CHECK at offset %d has no predicate", i)
	}
	open += i
	depth := 0
	for j := open; j < len(text); j++ {
		switch text[j] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return strings.Join(strings.Fields(text[open:j+1]), " "), j + 1
			}
		}
	}
	t.Fatalf("a CHECK at offset %d has an unbalanced predicate", i)

	return "", len(text)
}
