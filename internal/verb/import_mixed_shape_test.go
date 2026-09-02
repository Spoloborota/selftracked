package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The mixed worklog shape (§6.2, §10.1; amendment
// `worklog-mixed-increments-shape-is-refused`, task #240). splitIncrements
// builds one episode per increment from that increment's own cells, so before
// this door a row carrying `increments[]` AND its own top-level `commits` or
// `gate` had those cells read by nothing — not merged, not warned about, not
// stored — and the loss was invisible afterwards, no column holding the value.
//
// Both legs put the offending row SECOND in the worklog section, so the
// message's 1-based locator is asserted against a position it cannot reach by
// accident. The green control is not duplicated here: TestImportStructuralAndLegacy
// (internal/verb/import_test.go) imports a row with increments and no
// top-level cells and assertStructural pins INV-444's two split rows.

// mixedCorpus builds a corpus whose second worklog row bundles one increment
// beside the top-level cells `cells` supplies.
func mixedCorpus(cells string) string {
	return `{
      "epics": [{"slug":"mixed-epic","goal":"g"}],
      "tasks": [{"title":"a task the refused batch must not insert","date":"2026-01-02"}],
      "worklog": [
        {"epic":"mixed-epic","story":"S1","state":"DONE","date":"2026-01-03",
         "commits":"legacy: a lawful row"},
        {"epic":"mixed-epic","story":"S2","state":"DONE","date":"2026-01-04",` + cells + `
         "increments":[{"commits":"legacy: increment one"}]}
      ]
    }`
}

// assertMixedShapeRefused runs the corpus and pins the refusal's code, exit
// code, message operands and the assertions the exit code cannot make.
// wantFields are the field names the message must carry, absentField the one
// it must not — a row that set only `gate` is not sent looking for a `commits`
// cell.
func assertMixedShapeRefused(t *testing.T, corpus string, wantFields []string, absentField string) {
	t.Helper()
	dir := gitRepo(t)
	err := importFile(t, dir, corpus, true)

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "usage" {
		t.Fatalf("want the `usage` refusal, got %v", err)
	}
	if coded.Status != refusal {
		t.Fatalf("every importer refusal exits %d, got %d", refusal, coded.Status)
	}
	// The message locates the row — epic, story, and its 1-based position in
	// the corpus's worklog section — and names the offending fields.
	want := append([]string{`"mixed-epic"`, `"S2"`, "worklog row 2"}, wantFields...)
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Fatalf("the refusal must name %q, got %q", w, err.Error())
		}
	}
	if absentField != "" && strings.Contains(err.Error(), absentField) {
		t.Fatalf("the refusal must not name the absent %q cell, got %q", absentField, err.Error())
	}

	// The refusal precedes the split and every write, so the whole batch —
	// including its task and epic rows — reached no column.
	db := openInstance(t, dir)
	for _, q := range []string{
		`SELECT COUNT(*) FROM worklog`,
		`SELECT COUNT(*) FROM tasks`,
		`SELECT COUNT(*) FROM epics`,
	} {
		if n := queryString(t, db, q); n != "0" {
			t.Fatalf("the refused batch must write nothing; %s returned %s", q, n)
		}
	}
	assertDBGreen(t, db)
}

// TC-IMP-118: increments beside a top-level `commits`.
func TestImportRefusesIncrementsWithTopLevelCommits(t *testing.T) {
	assertMixedShapeRefused(t,
		mixedCorpus(`"commits":"legacy: the row's own cell",`),
		[]string{"top-level commits"}, "gate")
}

// TC-IMP-118: increments beside a top-level `gate` alone.
func TestImportRefusesIncrementsWithTopLevelGate(t *testing.T) {
	assertMixedShapeRefused(t,
		mixedCorpus(`"gate":"make gates",`),
		[]string{"top-level gate"}, "commits")
}
