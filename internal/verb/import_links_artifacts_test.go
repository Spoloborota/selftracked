package verb

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// A JSON task row carries `links[]` and `artifacts[]` (§6.2, §10.1; amendment
// `corpus-tasks-carry-links-and-artifacts`, task #242). A rehearsal import
// left 17 R13 advisories ("OPEN tasks with no live `home` link") because the
// corpus format had no field on a task row for either a task-to-task relation
// or a task-to-artifact link — `tasks.epic`, the one field that existed, is
// never read by R13 at all.

// r13Count is how many advisories R13 raises on the tracker under dir. It
// runs the rule itself through `verify`'s own entry point rather than a copy
// of its SQL: a restated query keeps passing when the rule's predicate moves,
// which is how the copy this replaced outlived two changes of that predicate.
func r13Count(t *testing.T, dir string) int {
	t.Helper()
	rep, err := verify.Run(t.Context(), filepath.Join(dir, instanceDir), verify.Full)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	n := 0
	for _, v := range rep.Advisory {
		if v.Rule == "R13" {
			n++
		}
	}
	return n
}

// artifactRoot and artifactFile are the one dictionary root and the one real
// file these fixtures register: a non-ephemeral class demands the file exist
// on disk at import time, the same rule a live `link` call meets.
const (
	artifactRoot = "docs"
	artifactFile = "home.md"
)

// registeredFile writes that file (internal/verb/artifacts.go's own rule).
func registeredFile(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, artifactRoot), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, artifactRoot, artifactFile), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// wantRefusalCode asserts the refusal's §6.1 code and exit status — the shape
// every importer refusal test in this package asserts — and hands back the
// message so a caller can go on to assert what it names.
func wantRefusalCode(t *testing.T, err error, code string) string {
	t.Helper()
	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != code {
		t.Fatalf("want a %q refusal, got %v", code, err)
	}
	if coded.Status != refusal {
		t.Fatalf("every importer refusal exits %d, got %d", refusal, coded.Status)
	}
	return coded.Message
}

// wantNothingWritten is the batch discipline: all four validation stages run
// over the whole corpus before the first row is written, so a corpus with one
// bad entry anywhere in `tasks[]` writes no task, no link and no artifact link.
func wantNothingWritten(t *testing.T, dir string) {
	t.Helper()
	db := openInstance(t, dir)
	for _, q := range []string{
		`SELECT COUNT(*) FROM tasks`,
		`SELECT COUNT(*) FROM task_links`,
		`SELECT COUNT(*) FROM task_artifacts`,
	} {
		if n := queryString(t, db, q); n != "0" {
			t.Fatalf("a refused batch must write nothing; %q returned %s", q, n)
		}
	}
}

// TC-IMP-124: a task whose corpus row names a `role: "home"` artifact clears
// R13, and an otherwise identical corpus without `artifacts[]` still trips it.
// The sibling is what makes the assertion about THIS amendment rather than
// about the fixture: that amendment left R13 alone and changed only what
// import writes.
func TestImportTaskArtifactClearsR13(t *testing.T) {
	t.Run("a-home-artifact-clears-the-advisory", func(t *testing.T) {
		dir := gitRepo(t)
		registeredFile(t, dir)
		if err := importFile(t, dir, `{
			"paths":[{"class":"research","scope":"","root":"docs"}],
			"tasks":[{"title":"homed","status":"OPEN",
			          "artifacts":[{"path":"research:home.md","role":"home"}]}]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		if n := queryString(t, db,
			`SELECT COUNT(*) FROM task_artifacts WHERE role = 'home'`); n != "1" {
			t.Fatalf("want exactly one home link written by import, got %s", n)
		}
		if n := r13Count(t, dir); n != 0 {
			t.Fatalf("a corpus-declared home must clear R13; %d OPEN task(s) still unhomed", n)
		}
		assertDBGreen(t, db)
	})

	t.Run("the-same-corpus-without-artifacts-still-trips-it", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir,
			`{"tasks":[{"title":"homed","status":"OPEN"}]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		if n := r13Count(t, dir); n != 1 {
			t.Fatalf("an OPEN task naming no home must stay advisory, got %d", n)
		}
	})
}

// TC-IMP-125: the two `not-found` legs of the artifact-existence stage — an
// unregistered `(class, scope)`, and a registered root whose file is absent.
// Both are the live `link` door's own refusals, reused rather than restated.
func TestImportTaskArtifactExistence(t *testing.T) {
	t.Run("an-unregistered-class-scope", func(t *testing.T) {
		dir := gitRepo(t)
		registeredFile(t, dir)
		err := importFile(t, dir, `{
			"tasks":[{"title":"t","status":"OPEN",
			          "artifacts":[{"path":"research:home.md","role":"home"}]}]}`, true)
		msg := wantRefusalCode(t, err, "not-found")
		if !strings.Contains(msg, "no registered root") {
			t.Fatalf("the message must name the missing dictionary row, got %q", msg)
		}
		wantNothingWritten(t, dir)
	})

	t.Run("a-registered-root-whose-file-is-absent", func(t *testing.T) {
		dir := gitRepo(t)
		if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o750); err != nil {
			t.Fatal(err)
		}
		err := importFile(t, dir, `{
			"paths":[{"class":"research","scope":"","root":"docs"}],
			"tasks":[{"title":"t","status":"OPEN",
			          "artifacts":[{"path":"research:gone.md","role":"home"}]}]}`, true)
		msg := wantRefusalCode(t, err, "not-found")
		if !strings.Contains(msg, "file not found") {
			t.Fatalf("the message must name the path it stat'd, got %q", msg)
		}
		wantNothingWritten(t, dir)
	})
}

// TC-IMP-131: two `artifacts[]` entries on ONE task that resolve to the same
// artifact are refused `constraint` BEFORE the INSERT, with the composed
// message §6.1 obliges — the row, both indices and the role the earlier entry
// claimed — where `task_artifacts`' `PRIMARY KEY (task, artifact)` used to
// abort with the driver's raw UNIQUE text (task #251). `role` is not part of
// that key, so the repeat is refused under a DIFFERENT role exactly as under
// the same one; the second leg is the control the key permits — one artifact
// named by two tasks, which must still import.
func TestImportTaskArtifactRepeatedOnOneTask(t *testing.T) {
	t.Run("one-task-naming-one-artifact-twice", func(t *testing.T) {
		dir := gitRepo(t)
		registeredFile(t, dir)
		err := importFile(t, dir, `{
			"paths":[{"class":"research","scope":"","root":"docs"}],
			"tasks":[{"title":"t","status":"OPEN",
			          "artifacts":[{"path":"research:home.md","role":"home"},
			                       {"path":"research:home.md","role":"evidence"}]}]}`, true)
		msg := wantRefusalCode(t, err, "constraint")
		if strings.Contains(msg, "UNIQUE constraint failed") {
			t.Fatalf("the driver's raw text must not reach the operator, got %q", msg)
		}
		for _, want := range []string{
			"tasks[] row 1", "artifacts[1]", "artifacts[0]", `role "home"`,
		} {
			if !strings.Contains(msg, want) {
				t.Fatalf("the message must name %s, got %q", want, msg)
			}
		}
		wantNothingWritten(t, dir)
	})

	t.Run("two-tasks-naming-one-artifact", func(t *testing.T) {
		dir := gitRepo(t)
		registeredFile(t, dir)
		if err := importFile(t, dir, `{
			"paths":[{"class":"research","scope":"","root":"docs"}],
			"tasks":[{"title":"a","status":"OPEN",
			          "artifacts":[{"path":"research:home.md","role":"home"}]},
			         {"title":"b","status":"OPEN",
			          "artifacts":[{"path":"research:home.md","role":"home"}]}]}`, true); err != nil {
			t.Fatalf("the key is (task, artifact); two tasks may share one artifact: %v", err)
		}
		db := openInstance(t, dir)
		if n := queryString(t, db, `SELECT COUNT(*) FROM task_artifacts`); n != "2" {
			t.Fatalf("want both links written, got %s", n)
		}
		assertDBGreen(t, db)
	})
}

// TC-IMP-126: the two mistakes that look alike and answer differently — a role
// outside §5.8's vocabulary is `constraint` (checkLinkRole's own token, reused
// unchanged), while `duplicates` in `links[].type` is `usage`, mirroring
// relType's refusal for the identical mistake at the live door.
func TestImportTaskVocabularyRefusals(t *testing.T) {
	t.Run("a-role-outside-the-vocabulary-is-constraint", func(t *testing.T) {
		dir := gitRepo(t)
		registeredFile(t, dir)
		err := importFile(t, dir, `{
			"paths":[{"class":"research","scope":"","root":"docs"}],
			"tasks":[{"title":"t","status":"OPEN",
			          "artifacts":[{"path":"research:home.md","role":"hoem"}]}]}`, true)
		msg := wantRefusalCode(t, err, "constraint")
		if !strings.Contains(msg, "home, origin-research") {
			t.Fatalf("the message must name the vocabulary, got %q", msg)
		}
		wantNothingWritten(t, dir)
	})

	t.Run("duplicates-in-a-link-type-is-usage", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"tasks":[{"title":"a","status":"OPEN"},
			         {"title":"b","status":"OPEN",
			          "links":[{"type":"duplicates","target":"tasks[0]"}]}]}`, true)
		msg := wantRefusalCode(t, err, "usage")
		if !strings.Contains(msg, "dup_of") {
			t.Fatalf("the message must send the author to dup_of, got %q", msg)
		}
		wantNothingWritten(t, dir)
	})

	t.Run("an-unknown-link-type-is-usage", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"tasks":[{"title":"a","status":"OPEN"},
			         {"title":"b","status":"OPEN",
			          "links":[{"type":"blocks","target":"tasks[0]"}]}]}`, true)
		wantRefusalCode(t, err, "usage")
		wantNothingWritten(t, dir)
	})
}

// TC-IMP-127: the same-batch positional spelling resolves against the ids the
// batch itself assigned — including a FORWARD reference, which is the whole
// reason the pass runs after every task has an id — and an index past the
// corpus's own `tasks[]` is `not-found`.
func TestImportTaskLinkPositionalTarget(t *testing.T) {
	t.Run("a-forward-reference-resolves", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, `{
			"tasks":[{"title":"a","status":"OPEN","links":[{"type":"depends","target":"tasks[1]"}]},
			         {"title":"b","status":"OPEN"}]}`, true); err != nil {
			t.Fatalf("import: %v", err)
		}
		db := openInstance(t, dir)
		from := queryString(t, db, `SELECT id FROM tasks WHERE title = 'a'`)
		to := queryString(t, db, `SELECT id FROM tasks WHERE title = 'b'`)
		got := queryString(t, db,
			`SELECT from_task || '->' || to_task || ':' || type FROM task_links`)
		if want := from + "->" + to + ":depends"; got != want {
			t.Fatalf("want the batch's own assigned ids %q, got %q", want, got)
		}
		assertDBGreen(t, db)
	})

	t.Run("an-out-of-range-index", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"tasks":[{"title":"a","status":"OPEN","links":[{"type":"relates","target":"tasks[2]"}]},
			         {"title":"b","status":"OPEN"}]}`, true)
		wantRefusalCode(t, err, "not-found")
		wantNothingWritten(t, dir)
	})

	t.Run("a-target-in-neither-spelling", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"tasks":[{"title":"a","status":"OPEN","links":[{"type":"relates","target":"task 2"}]},
			         {"title":"b","status":"OPEN"}]}`, true)
		wantRefusalCode(t, err, "usage")
		wantNothingWritten(t, dir)
	})
}

// TC-IMP-128: the absolute spelling resolves a task that existed BEFORE this
// batch — the shape `dup_of` already resolves against — and a nonexistent id
// is `not-found`.
func TestImportTaskLinkAbsoluteTarget(t *testing.T) {
	t.Run("an-already-present-task-resolves", func(t *testing.T) {
		dir := gitRepo(t)
		if err := importFile(t, dir, `{"tasks":[{"title":"first","status":"OPEN"}]}`, true); err != nil {
			t.Fatalf("first import: %v", err)
		}
		db := openInstance(t, dir)
		first := queryString(t, db, `SELECT id FROM tasks WHERE title = 'first'`)
		if err := importOnce(t, dir, `{
			"tasks":[{"title":"second","status":"OPEN",
			          "links":[{"type":"supersedes","target":"#`+first+`"}]}]}`, true); err != nil {
			t.Fatalf("second import: %v", err)
		}
		second := queryString(t, db, `SELECT id FROM tasks WHERE title = 'second'`)
		got := queryString(t, db,
			`SELECT from_task || '->' || to_task || ':' || type FROM task_links`)
		if want := second + "->" + first + ":supersedes"; got != want {
			t.Fatalf("want the cross-batch pair %q, got %q", want, got)
		}
		assertDBGreen(t, db)
	})

	t.Run("a-nonexistent-id", func(t *testing.T) {
		dir := gitRepo(t)
		err := importFile(t, dir, `{
			"tasks":[{"title":"a","status":"OPEN","links":[{"type":"relates","target":"#404"}]}]}`, true)
		wantRefusalCode(t, err, "not-found")
		wantNothingWritten(t, dir)
	})
}

// TC-IMP-129: md-table can author neither field — `knownColumns` accepts no
// such heading — so the exclusion is a documentation leg, not a refusal one:
// the same task imports green through md-table, carrying no link and no
// artifact, exactly as an epic authored in md-table carries no `criteria`.
func TestImportMdTableCarriesNeitherField(t *testing.T) {
	for _, col := range []string{"links", "artifacts"} {
		if _, ok := knownColumns[secTasks][col]; ok {
			t.Fatalf("md-table must define no %q column on a task row", col)
		}
	}
	dir := gitRepo(t)
	seedInstance(t, dir)
	path := filepath.Join(dir, "corpus.md")
	body := "## tasks\n\n| title | status |\n| --- | --- |\n| a | OPEN |\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	if err := runImport(e, path, formatMdTable, true); err != nil {
		t.Fatalf("an md-table corpus with no link or artifact fields must import green: %v", err)
	}
	db := openInstance(t, dir)
	for _, q := range []string{
		`SELECT COUNT(*) FROM task_links`,
		`SELECT COUNT(*) FROM task_artifacts`,
	} {
		if n := queryString(t, db, q); n != "0" {
			t.Fatalf("md-table can write neither table; %q returned %s", q, n)
		}
	}
}

// TC-IMP-130: an absolute `#id` that resolves to a task THIS SAME BATCH
// inserted is refused `usage`, naming the `tasks[N]` spelling to use instead.
// A corpus author cannot know a batch's AUTOINCREMENT id in advance — the
// premise validateDupTarget states for `dup_of` — so such an id is never an
// intention, only a corpus written against one instance and read into another.
func TestImportTaskLinkAbsoluteIDInsideTheBatch(t *testing.T) {
	dir := gitRepo(t)
	// The first import fixes the ids the second batch will assign: with #1
	// already taken, the two tasks below land as #2 and #3, so "#3" is an
	// absolute id pointing INSIDE this batch.
	if err := importFile(t, dir, `{"tasks":[{"title":"first","status":"OPEN"}]}`, true); err != nil {
		t.Fatalf("first import: %v", err)
	}
	db := openInstance(t, dir)
	before := queryString(t, db, `SELECT COUNT(*) FROM tasks`)

	err := importOnce(t, dir, `{
		"tasks":[{"title":"a","status":"OPEN","links":[{"type":"depends","target":"#3"}]},
		         {"title":"b","status":"OPEN"}]}`, true)
	msg := wantRefusalCode(t, err, "usage")
	if !strings.Contains(msg, "tasks[1]") {
		t.Fatalf("the message must name the position to use instead, got %q", msg)
	}
	if n := queryString(t, db, `SELECT COUNT(*) FROM tasks`); n != before {
		t.Fatalf("a refused batch writes no task; %s rows before, %s after", before, n)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM task_links`,
		`SELECT COUNT(*) FROM task_artifacts`,
	} {
		if n := queryString(t, db, q); n != "0" {
			t.Fatalf("a refused batch writes nothing; %q returned %s", q, n)
		}
	}
}

// A task's link to ITSELF is refused `constraint` ahead of `task_links`' own
// `CHECK (from_task <> to_task)`, the relationship checkLinkRole holds to the
// role CHECK (drafter's note 2 of the amendment).
func TestImportTaskLinkToItself(t *testing.T) {
	dir := gitRepo(t)
	err := importFile(t, dir, `{
		"tasks":[{"title":"a","status":"OPEN","links":[{"type":"relates","target":"tasks[0]"}]}]}`, true)
	wantRefusalCode(t, err, "constraint")
	wantNothingWritten(t, dir)
}

// A blank required field in either array is stage one's `usage` refusal,
// naming the row, the array and the 0-based index within it.
func TestImportTaskLinkShapeRefusals(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{
			"empty-link-type",
			`{"tasks":[{"title":"a","status":"OPEN","links":[{"type":"","target":"#1"}]}]}`,
			"links[0] has an empty type",
		},
		{
			"empty-link-target",
			`{"tasks":[{"title":"a","status":"OPEN","links":[{"type":"relates","target":""}]}]}`,
			"links[0] has an empty target",
		},
		{
			"empty-artifact-path",
			`{"tasks":[{"title":"a","status":"OPEN","artifacts":[{"path":"","role":"home"}]}]}`,
			"artifacts[0] has an empty path",
		},
		{
			"empty-artifact-role",
			`{"tasks":[{"title":"a","status":"OPEN","artifacts":[{"path":"research:x.md","role":""}]}]}`,
			"artifacts[0] has an empty role",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := gitRepo(t)
			msg := wantRefusalCode(t, importFile(t, dir, tc.body, true), "usage")
			if !strings.Contains(msg, tc.want) {
				t.Fatalf("want a message naming %q, got %q", tc.want, msg)
			}
			if !strings.Contains(msg, "tasks[] row 1") {
				t.Fatalf("the message must carry the row locator, got %q", msg)
			}
			wantNothingWritten(t, dir)
		})
	}
}

// The corpus struct's two new fields are the JSON reader's COMPLETE set of
// link/artifact producers: nothing else on a task row reaches either table.
func TestImportTaskLinkFieldsDecode(t *testing.T) {
	dir := gitRepo(t)
	registeredFile(t, dir)
	if err := importFile(t, dir, `{
		"paths":[{"class":"research","scope":"web","root":"docs"}],
		"tasks":[{"title":"a","status":"OPEN",
		          "artifacts":[{"path":"research@web:home.md","role":"evidence"}],
		          "links":[{"type":"relates","target":"tasks[1]"}]},
		         {"title":"b","status":"OPEN"}]}`, true); err != nil {
		t.Fatalf("import: %v", err)
	}
	inst := openInstance(t, dir)
	if got := queryString(t, inst, `SELECT class || '@' || scope || ':' || relpath FROM artifacts`); got !=
		"research@web:home.md" {
		t.Fatalf("the scoped reference must resolve as a live link resolves it, got %q", got)
	}
	if n := queryString(t, inst, `SELECT COUNT(*) FROM task_artifacts WHERE role = 'evidence'`); n != "1" {
		t.Fatalf("want the non-home role written too, got %s", n)
	}
	assertDBGreen(t, inst)
}
