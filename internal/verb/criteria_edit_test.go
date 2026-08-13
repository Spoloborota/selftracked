package verb

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// The amendment `a-criterion-can-be-corrected` (task #65). The assertions
// this door owes are about the STORED row, never about the printed line: a
// correction verb whose refusal fires after the UPDATE would be the defect
// in its own repair, and only a read of the columns tells the two apart.
// The scenarios the CLI can state end to end — the red-then-green close, the
// three event shapes, the kind flip, the refusal set — live in
// internal/cli/testdata/criteria-edit.txtar and terminal-epic.txtar; what is
// here is what a fixture cannot see: column values, an independent bound
// oracle, and byte-level text the repository must not carry in a file.

const editEpic = "corr"

// seedEditable is an ACTIVE epic with no criteria yet, in a fresh instance
// whose derived pair exists (the verb tail writes STATE.md, and half of
// what a refusal must leave untouched is that file).
func seedEditable(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbEpic, "create", editEpic, "--goal", "a goal with acceptance")
	runVerb(t, verbEpic, "activate", editEpic)

	return dir
}

// runVerbJSON is runVerb with the success document kept: §6.1 makes a
// `--json` answer one value and nothing beside it, which is an assertion on
// stdout that runVerb discards.
func runVerbJSON(t *testing.T, argv ...string) string {
	t.Helper()

	reg := &cli.Registry{}
	for _, v := range Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}
	var out, errOut strings.Builder
	if code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, argv); code != 0 {
		t.Fatalf("%v exited %d: %s", argv, code, errOut.String())
	}

	return out.String()
}

// storedCriterionRow reads one row's three columns out of the instance
// database — the verb's own store, not its output.
func storedCriterionRow(t *testing.T, dir string, seq int64) storedCriterion {
	t.Helper()

	db, err := schema.OpenRead(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var row storedCriterion
	if err := db.QueryRowContext(context.Background(),
		`SELECT criterion, met, evidence FROM epic_criteria WHERE epic = ? AND seq = ?`,
		editEpic, seq).Scan(&row.criterion, &row.met, &row.evidence); err != nil {
		t.Fatalf("read criterion %d: %v", seq, err)
	}

	return row
}

// requireCleared is the reset in the only form that counts: both columns at
// the state `criteria add` creates, read back from the store.
func requireCleared(t *testing.T, row storedCriterion, wantText string) {
	t.Helper()

	if row.criterion != wantText {
		t.Errorf("criterion text %q, want %q", row.criterion, wantText)
	}
	if row.met {
		t.Error("met survived the edit; an attestation attests a wording")
	}
	if row.evidence != "" {
		t.Errorf("evidence survived the edit: %q", row.evidence)
	}
}

// TestCriteriaEditResetsAcceptance drives both routes an acceptance record
// arrives by — the owner's attestation and `criteria check`'s recorded PASS
// line — and asserts the reset on the stored columns in each.
func TestCriteriaEditResetsAcceptance(t *testing.T) {
	dir := seedEditable(t)

	runVerb(t, verbCriteria, subAdd, editEpic, "--text", "the owner has read the report")
	runVerb(t, verbCriteria, "met", editEpic, "1", "--evidence", "read and confirmed")
	if row := storedCriterionRow(t, dir, 1); !row.met || row.evidence == "" {
		t.Fatalf("setup: criterion 1 is not attested: %+v", row)
	}
	runVerb(t, verbCriteria, subEdit, editEpic, "1", "--text", "the owner has read the FINAL report")
	requireCleared(t, storedCriterionRow(t, dir, 1), "the owner has read the FINAL report")

	// The runnable half: `criteria check` records a PASS line as evidence and
	// leaves it standing. The edit clears that line too — it names a command
	// the row no longer holds.
	runVerb(t, verbCriteria, subAdd, editEpic, "--text", "$ true")
	runVerb(t, verbCriteria, "check", editEpic)
	if row := storedCriterionRow(t, dir, 2); !strings.Contains(row.evidence, "PASS") {
		t.Fatalf("setup: criterion 2 carries no recorded run: %+v", row)
	}
	runVerb(t, verbCriteria, subEdit, editEpic, "2", "--criterion", "$ test -d .")
	requireCleared(t, storedCriterionRow(t, dir, 2), "$ test -d .")
}

// TestCriteriaEditNoChangeSpendsNothing is the refusal's whole point: the
// stored acceptance is still there afterwards. The exit code alone would
// pass against a verb that refused after clearing the two columns.
func TestCriteriaEditNoChangeSpendsNothing(t *testing.T) {
	dir := seedEditable(t)

	const text = "the owner has read the report"
	runVerb(t, verbCriteria, subAdd, editEpic, "--text", text)
	runVerb(t, verbCriteria, "met", editEpic, "1", "--evidence", "read and confirmed")

	code, jsonCode, _ := runVerbRefused(t, verbCriteria, subEdit, editEpic, "1", "--text", text)
	if code != refusal || jsonCode != "no-change" {
		t.Fatalf("an identical text must refuse no-change at exit 1; got %d/%q", code, jsonCode)
	}
	row := storedCriterionRow(t, dir, 1)
	if row.criterion != text || !row.met || row.evidence != "read and confirmed" {
		t.Fatalf("the refusal spent the attestation it exists to protect: %+v", row)
	}
}

// TestCriteriaEditEventBoundsBothOperands pins §5.9's detail contract at this
// door: the events trail carries pointers, not archives, so an old value past
// the 40-rune bound is clipped with the `…` marker and so is the new one.
//
// The expectation is built by an INDEPENDENT oracle (`boundedCut`, the
// precedent artifacts_test.go set) rather than by calling `bounded` — a test
// that calls the function under test asserts only that it is deterministic.
func TestCriteriaEditEventBoundsBothOperands(t *testing.T) {
	dir := seedEditable(t)

	old := strings.Repeat("o", editPrefix+7)
	replacement := strings.Repeat("n", editPrefix+7)
	runVerb(t, verbCriteria, subAdd, editEpic, "--text", old)
	runVerb(t, verbCriteria, subEdit, editEpic, "1", "--text", replacement)

	want := "edit 1: " + boundedCut(old) + "→" + boundedCut(replacement)
	dumpText := readDerived(t, filepath.Join(dir, instanceDir, dumpFile))
	if !strings.Contains(dumpText, want) {
		t.Errorf("the events detail is not bounded on both operands\nwant substring %q", want)
	}
	// The full new value IS in the row: the bound is the trail's, not the
	// store's, and a bounded row would be data loss rather than a pointer.
	if got := storedCriterionRow(t, dir, 1).criterion; got != replacement {
		t.Errorf("the stored criterion was clipped: %q", got)
	}
}

// TestCriteriaEditTextGates walks the gates the creation door holds and
// proves the correction door holds them too. Without this the verb is a
// BYPASS: a criterion no surface settles honestly could be written by
// editing a lawful one into that shape.
//
// Every case asserts the flag spelling the caller used is the one quoted,
// and that the derived pair is byte-identical afterwards.
func TestCriteriaEditTextGates(t *testing.T) {
	dir := seedEditable(t)

	const lawfulText = "the owner has read the report"
	runVerb(t, verbCriteria, subAdd, editEpic, "--text", lawfulText)
	wantDump, wantState := derivedPair(t, dir)

	cases := []struct {
		name     string
		flag     string
		value    string
		wantCode string
		wantMsg  string
	}{
		{"blank", "--" + criterionName, "   ", "usage", "criteria edit requires --text"},
		{"invalid-utf8", "--" + criterionName, invalidValue, codeInvalidUTF8, invalidAt},
		{"invalid-utf8-alias", "--" + criterionAlias, invalidValue, codeInvalidUTF8, "--" + criterionAlias},
		{"control-char", "--" + criterionName, "a\x01b", codeControlChars, "0x01"},
		{"control-char-alias", "--" + criterionAlias, "a\x01b", codeControlChars, "--" + criterionAlias},
		{"bare-runnable", "--" + criterionName, "$ ", "usage", "names no command"},
		// Spaces, not a tab: a tab is a C0 character and would meet the
		// control gate above this one, testing the wrong rule.
		{"runnable-whitespace-only", "--" + criterionAlias, "$    ", "usage", "names no command"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, jsonCode, msg := runVerbRefused(t, verbCriteria, subEdit, editEpic, "1", tc.flag, tc.value)
			if code != refusal || jsonCode != tc.wantCode {
				t.Fatalf("got %d/%q, want %d/%q (%s)", code, jsonCode, refusal, tc.wantCode, msg)
			}
			if !strings.Contains(msg, tc.wantMsg) {
				t.Errorf("the refusal must name %q; got %q", tc.wantMsg, msg)
			}
			requireSafeMessage(t, msg)
			requireUnchanged(t, dir, wantDump, wantState)
			if got := storedCriterionRow(t, dir, 1).criterion; got != lawfulText {
				t.Errorf("a refused edit rewrote the row: %q", got)
			}
		})
	}
}

// TestCriteriaEditJSONSuccessIsOneDocument is the obligation the
// registry-walking sweep does not make: TestEveryRegisteredVerbHasJSON
// asserts that a sub DECLARES --json, never what its document says.
func TestCriteriaEditJSONSuccessIsOneDocument(t *testing.T) {
	dir := seedEditable(t)

	runVerb(t, verbCriteria, subAdd, editEpic, "--text", "the owner has read the report")
	out := runVerbJSON(t, verbCriteria, subEdit, editEpic, "1", "--text", "the owner has read the FINAL report", "--json")

	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("stdout is not one JSON document: %q", out)
	}
	if len(doc) != 4 {
		t.Errorf("the document carries %d keys, want the four the line names: %v", len(doc), doc)
	}
	if doc[jsonEpicKey] != editEpic || doc[jsonActionKey] != subEdit || doc["met"] != false {
		t.Errorf("the keys do not carry what the text line says: %v", doc)
	}
	if seq, ok := doc["seq"].(float64); !ok || seq != 1 {
		t.Errorf("seq %v, want 1", doc["seq"])
	}
	// The keys agree with the store: `met: false` is a claim about the row.
	if row := storedCriterionRow(t, dir, 1); row.met {
		t.Error(`the document reports "met": false over a row that is met`)
	}
}
