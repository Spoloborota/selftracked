package verb

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TC-TASK-215: `show` on a task prints its relations (amendment
// `show-prints-the-relations`): one `relations:` line per edge before the
// artifacts, its own edges first and then the inbound ones, each by type and
// then by the other task's id, the other task's status in parentheses and
// the edge's note after a dash; `--json` carries them under `relations`,
// present and [] when the task has none.
func TestShowPrintsTheRelations(t *testing.T) {
	homeInstance(t)
	runVerb(t, verbCreate, "--title", "a", "--status", "OPEN")
	runVerb(t, verbCreate, "--title", "b", "--status", "OPEN")
	// Two edges of one type and direction, the larger id added first.
	runVerb(t, verbCreate, "--title", "c", "--status", "OPEN", "--depends", "2", "--relates", "2", "--relates", "1")
	runVerb(t, "rel", "add", "1", "depends", "3", "--note", "after c")

	page := fmt.Sprint(runVerbEnv(t, "show", "3").Stdout)
	want := []string{
		"  relations: depends #2 (OPEN)",
		"  relations: relates #1 (OPEN)",
		"  relations: relates #2 (OPEN)",
		"  relations: depends (inbound) #1 (OPEN) — after c",
	}
	var got []string
	for line := range strings.SplitSeq(page, "\n") {
		if strings.HasPrefix(line, "  relations: ") {
			got = append(got, line)
		}
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("show 3 relation lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	var doc struct {
		Relations []relation `json:"relations"`
	}
	if err := json.Unmarshal([]byte(fmt.Sprint(runVerbEnv(t, "show", "3", "--json").Stdout)), &doc); err != nil {
		t.Fatal(err)
	}
	if wantDoc := []relation{
		{Type: "depends", Task: "#2", Status: "OPEN"},
		{Type: "relates", Task: "#1", Status: "OPEN"},
		{Type: "relates", Task: "#2", Status: "OPEN"},
		{Type: "depends", Task: "#1", Status: "OPEN", Inbound: true, Note: "after c"},
	}; !slices.Equal(doc.Relations, wantDoc) {
		t.Errorf("show --json relations: %+v, want %+v", doc.Relations, wantDoc)
	}

	// relates is symmetric: from its other end it reads the same, unmarked.
	if p := fmt.Sprint(runVerbEnv(t, "show", "1").Stdout); !strings.Contains(p, "  relations: relates #3 (OPEN)\n") ||
		strings.Contains(p, "relates (inbound)") {
		t.Errorf("show 1 must print the relates edge to #3 unmarked:\n%s", p)
	}
	var one struct {
		Relations []relation `json:"relations"`
	}
	if err := json.Unmarshal([]byte(fmt.Sprint(runVerbEnv(t, "show", "1", "--json").Stdout)), &one); err != nil {
		t.Fatal(err)
	}
	for _, r := range one.Relations {
		if r.Type == relRelates && r.Inbound {
			t.Errorf("show 1 --json marks the symmetric relates edge inbound: %+v", r)
		}
	}

	runVerb(t, verbCreate, "--title", "alone", "--status", "OPEN")
	if out := fmt.Sprint(runVerbEnv(t, "show", "4", "--json").Stdout); !strings.Contains(out, `"relations":[]`) {
		t.Errorf("a task with no edge carries relations []: %s", out)
	}
}
