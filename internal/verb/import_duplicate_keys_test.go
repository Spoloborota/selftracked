package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The duplicate-key pre-pass (§6.2; amendment
// `corpus-json-refuses-duplicate-keys`, task #241). `DisallowUnknownFields`
// rejects a key with NO matching field and says nothing about a KNOWN field
// written twice, which encoding/json resolves last-wins — so before this door
// a corpus whose task row carried `"title"` twice imported its SECOND value at
// exit 0, the first reaching no column and nothing downstream able to report
// it.
//
// The two red legs put the duplicate at different depths — a top-level array's
// element and an object nested two arrays down — so the path the message
// renders is asserted against a locator it cannot reach by accident. The two
// green legs are the reason the check keeps a stack rather than one flat set:
// the same key name in a sibling object and at a different nesting level is
// lawful and stays lawful.

// dupKeyGreenCorpus repeats `title` across two SIBLING task rows and `note`
// across three nesting levels — two tasks and two increments — and must
// import unchanged.
const dupKeyGreenCorpus = `{
      "epics": [{"slug":"dup-epic","goal":"g"}],
      "tasks": [
        {"title":"first task","note":"a note","date":"2026-01-02"},
        {"title":"second task","note":"a note","date":"2026-01-03"}
      ],
      "worklog": [
        {"epic":"dup-epic","story":"S1","state":"DONE","date":"2026-01-04",
         "increments":[{"commits":"legacy: one","note":"a note"},
                       {"commits":"legacy: two","note":"a note"}]}
      ]
    }`

// assertDuplicateKeyRefused runs the corpus and pins the refusal's code, its
// exit code, the two message operands — the key and the object path — and the
// assertion the exit code cannot make: the refused batch wrote nothing.
func assertDuplicateKeyRefused(t *testing.T, corpus, wantKey, wantPath string) {
	t.Helper()
	dir := gitRepo(t)
	err := importFile(t, dir, corpus, true)

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "format" {
		t.Fatalf("want the `format` refusal, got %v", err)
	}
	if coded.Status != refusal {
		t.Fatalf("every importer refusal exits %d, got %d", refusal, coded.Status)
	}
	for _, want := range []string{`duplicate key "` + wantKey + `"`, wantPath} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal must name %q, got %q", want, err.Error())
		}
	}

	// The pre-pass precedes the decode and every write, so the whole corpus —
	// not merely its offending object — reached no column.
	db := openInstance(t, dir)
	for _, q := range []string{
		`SELECT COUNT(*) FROM tasks`,
		`SELECT COUNT(*) FROM epics`,
		`SELECT COUNT(*) FROM worklog`,
	} {
		if n := queryString(t, db, q); n != "0" {
			t.Fatalf("the refused corpus must write nothing; %s returned %s", q, n)
		}
	}
	assertDBGreen(t, db)
}

// TC-IMP-119: `title` twice in one task row.
func TestImportRefusesADuplicateKeyInATaskRow(t *testing.T) {
	assertDuplicateKeyRefused(t,
		`{"tasks":[{"title":"the first value","title":"the second value","date":"2026-01-02"}]}`,
		"title", "tasks[0]")
}

// TC-IMP-119: the same defect two arrays down, where a flat set would either
// miss it or fire on the lawful repetitions above it.
func TestImportRefusesADuplicateKeyInANestedIncrement(t *testing.T) {
	assertDuplicateKeyRefused(t, `{
      "epics": [{"slug":"dup-epic","goal":"g"}],
      "worklog": [
        {"epic":"dup-epic","story":"S1","state":"DONE","date":"2026-01-04",
         "increments":[{"commits":"legacy: one"},
                       {"commits":"legacy: two","note":"the first","note":"the second"}]}
      ]
    }`, "note", "worklog[0].increments[1]")
}

// TC-IMP-119, the green half: one key name repeated across siblings and
// across nesting levels imports exactly as it did before the pre-pass.
func TestImportAdmitsARepeatedKeyNameInDifferentObjects(t *testing.T) {
	dir := gitRepo(t)
	if err := importFile(t, dir, dupKeyGreenCorpus, true); err != nil {
		t.Fatalf("a key name repeated across objects is lawful: %v", err)
	}
	db := openInstance(t, dir)
	if n := queryString(t, db, `SELECT COUNT(*) FROM tasks`); n != "2" {
		t.Fatalf("both sibling task rows must land; want 2, got %s", n)
	}
	if n := queryString(t, db, `SELECT COUNT(*) FROM worklog`); n != "2" {
		t.Fatalf("both increments must land as episodes; want 2, got %s", n)
	}
	assertDBGreen(t, db)
}

// A malformed corpus keeps exactly one message and it is the one it already
// met: the pre-pass drops what it found and lets `Decode` report the syntax
// error, so the duplicate above the truncation does not rename the failure.
func TestMalformedCorpusKeepsItsSyntaxRefusal(t *testing.T) {
	_, err := parseJSON([]byte(`{"tasks":[{"title":"a","title":"b"`))
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "format" {
		t.Fatalf("want the `format` refusal, got %v", err)
	}
	if strings.Contains(err.Error(), "duplicate key") {
		t.Fatalf("a truncated corpus must keep the decoder's message, got %q", err.Error())
	}
}

// The root object has no path segment to render, so it is named in words.
func TestDuplicateKeyAtTheRootNamesTheTopLevelObject(t *testing.T) {
	_, err := parseJSON([]byte(`{"tasks":[],"tasks":[]}`))
	if err == nil || !strings.Contains(err.Error(), `duplicate key "tasks" in the top-level object`) {
		t.Fatalf("want the root locator, got %v", err)
	}
}
