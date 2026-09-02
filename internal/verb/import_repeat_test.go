package verb

import (
	"errors"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// The corpus repeat guard (§6.2, §10.1; amendment
// `import-tasks-refuse-a-repeat-corpus`, task #239). A task row has no natural
// key and no uniqueness constraint, so before this door a byte-identical
// corpus imported twice inserted every task it declared a second time at exit
// 0, with nothing red anywhere.

// repeatCorpus is the smallest corpus that exhibits the defect: one task row,
// nothing else. Both legs below reuse it, so the fixture and the guard's key
// (the bytes) are the same object.
const repeatCorpus = `{"tasks":[{"title":"only task","date":"2026-01-02"}]}`

// TC-IMP-116: the same corpus, byte-identical, refused the second time.
func TestImportRefusesAByteIdenticalRepeat(t *testing.T) {
	dir := gitRepo(t)
	if err := importFile(t, dir, repeatCorpus, false); err != nil {
		t.Fatalf("the first import must land: %v", err)
	}
	db := openInstance(t, dir)
	at := queryString(t, db,
		`SELECT at FROM events WHERE entity GLOB 'corpus:*' AND event = 'import'`)

	err := importOnce(t, dir, repeatCorpus, false)
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "corpus-already-imported" {
		t.Fatalf("want the named `corpus-already-imported` refusal, got %v", err)
	}
	if coded.Status != refusal {
		t.Fatalf("every importer refusal exits %d, got %d", refusal, coded.Status)
	}
	// The message names the recorded base name and the earlier import's `at`:
	// the operator's two questions are which file this was and when it landed.
	for _, want := range []string{"corpus.json", at} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal must name %q, got %q", want, err.Error())
		}
	}
	// The exit code cannot make these two: the whole batch is rejected before
	// any row is written, so neither the task nor a second fingerprint row
	// reaches the store.
	if n := queryString(t, db, `SELECT COUNT(*) FROM tasks`); n != "1" {
		t.Fatalf("the refused batch must insert no task row; want 1 task, got %s", n)
	}
	if n := queryString(t, db,
		`SELECT COUNT(*) FROM events WHERE entity GLOB 'corpus:*'`); n != "1" {
		t.Fatalf("a refused corpus records nothing; want 1 fingerprint row, got %s", n)
	}
	assertDBGreen(t, db)
}

// TC-IMP-117: the bar is byte identity and not logical similarity — a second
// corpus differing in bytes lands, and records its own fingerprint. This is
// what keeps §10's sanctioned delta round working.
func TestImportAdmitsACorpusWithDifferentBytes(t *testing.T) {
	dir := gitRepo(t)
	if err := importFile(t, dir, repeatCorpus, false); err != nil {
		t.Fatalf("the first import must land: %v", err)
	}
	if err := importOnce(t, dir, `{"tasks":[{"title":"second task","date":"2026-01-02"}]}`, false); err != nil {
		t.Fatalf("a corpus with different bytes must land: %v", err)
	}
	db := openInstance(t, dir)
	if n := queryString(t, db, `SELECT COUNT(*) FROM tasks`); n != "2" {
		t.Fatalf("both corpora insert their rows; want 2 tasks, got %s", n)
	}
	// Two rows under two DIFFERENT entities: the fingerprint is per corpus,
	// so a second registry row is what a second corpus produces.
	if n := queryString(t, db,
		`SELECT COUNT(DISTINCT entity) FROM events
		 WHERE entity GLOB 'corpus:*' AND event = 'import'`); n != "2" {
		t.Fatalf("want 2 distinct corpus fingerprints, got %s", n)
	}
	// The detail carries the format the reader used and the bounded base name
	// — what a reader needs to reproduce the import, and never the path, which
	// would carry a home directory into a published dump.
	if got := queryString(t, db,
		`SELECT detail FROM events WHERE entity GLOB 'corpus:*' ORDER BY seq LIMIT 1`); got != "json corpus corpus.json" {
		t.Fatalf("want the format and the bounded base name, got %q", got)
	}
	assertDBGreen(t, db)
}

// The fingerprint's own shape: 64 lowercase hex digits of the bytes AS READ,
// which is what §7's R8 exemption matches on and what the entity carries.
func TestCorpusFingerprintIsSixtyFourLowercaseHexDigits(t *testing.T) {
	got := corpusFingerprint([]byte(repeatCorpus))
	if len(got) != 64 {
		t.Fatalf("want 64 hex digits, got %d (%q)", len(got), got)
	}
	if strings.Trim(got, "0123456789abcdef") != "" {
		t.Fatalf("want lowercase hex only, got %q", got)
	}
	if same := corpusFingerprint([]byte(repeatCorpus + "\n")); same == got {
		t.Fatal("one added byte must change the fingerprint")
	}
}
