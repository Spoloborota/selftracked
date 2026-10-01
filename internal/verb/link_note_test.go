package verb

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/schema"
)

// TC-ART-50: `link --note` (amendment `link-carries-a-note`). The note is
// written to the link row always and to `artifacts.note` only by the call
// that creates the artifact row; `show`'s forward artifact line appends a
// non-empty note after the role, in text and in --json, and appends nothing
// for an empty one; the link event's detail does not carry it; a given but
// blank note and a control character are refused at the door.
func TestLinkNoteIsWrittenAndShown(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init")
	git(t, dir, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed")
	seedInstance(t, dir)

	runVerb(t, "paths", "set", "run", "work/runs", "--ephemeral")
	runVerb(t, "epic", "create", "e", "--goal", "g")
	runVerb(t, "create", "--title", "one")
	runVerb(t, "create", "--title", "two")

	runVerb(t, "link", "1", "run:a.txt", "--role", "run", "--note", "why it grounds")
	runVerb(t, "link", "2", "run:a.txt", "--role", "evidence", "--note", "other prose")
	runVerb(t, "link", "epic:e", "run:b.txt", "--role", "evidence")
	runVerb(t, "link", "epic:e", "run:d.txt", "--role", "evidence", "--note", "epic prose")
	// An empty value is the absent-flag sentinel: it writes nothing.
	runVerb(t, "link", "1", "run:e.txt", "--role", "run", "--note", "")

	db, err := schema.OpenRead(filepath.Join(dir, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	stored := func(q string, args ...any) string {
		t.Helper()
		var s string
		if err := db.QueryRowContext(t.Context(), q, args...).Scan(&s); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return s
	}

	t.Run("the link row always carries the note", func(t *testing.T) {
		taskNote := `SELECT l.note FROM task_artifacts l JOIN artifacts a ON a.id = l.artifact
			WHERE l.task = ? AND a.relpath = ?`
		for _, c := range []struct {
			task      int
			rel, want string
		}{{1, "a.txt", "why it grounds"}, {2, "a.txt", "other prose"}, {1, "e.txt", ""}} {
			if got := stored(taskNote, c.task, c.rel); got != c.want {
				t.Errorf("task_artifacts.note for #%d %s = %q; want %q", c.task, c.rel, got, c.want)
			}
		}
		epicNote := `SELECT l.note FROM epic_artifacts l JOIN artifacts a ON a.id = l.artifact
			WHERE l.epic = 'e' AND a.relpath = ?`
		for rel, want := range map[string]string{"b.txt": "", "d.txt": "epic prose"} {
			if got := stored(epicNote, rel); got != want {
				t.Errorf("epic_artifacts.note for %s = %q; want %q", rel, got, want)
			}
		}
	})

	t.Run("the artifact row keeps the creating call's note", func(t *testing.T) {
		if got := stored(`SELECT note FROM artifacts WHERE relpath = 'a.txt'`); got != "why it grounds" {
			t.Errorf("artifacts.note after a second link with another note = %q; want the first caller's", got)
		}
		for rel, want := range map[string]string{"b.txt": "", "e.txt": "", "d.txt": "epic prose"} {
			if got := stored(`SELECT note FROM artifacts WHERE relpath = ?`, rel); got != want {
				t.Errorf("artifacts.note for %s = %q; want %q", rel, got, want)
			}
		}
	})

	t.Run("the event detail does not carry the note", func(t *testing.T) {
		if got := stored(`SELECT detail FROM events WHERE event = 'link' AND entity = '#1'`); got != "run run:a.txt" {
			t.Errorf("link event detail = %q; want %q", got, "run run:a.txt")
		}
	})

	t.Run("show appends a non-empty note and nothing for an empty one", func(t *testing.T) {
		text := showText(t, "show", "1")
		if !strings.Contains(text, "run:a.txt (run) — why it grounds\n") {
			t.Errorf("show 1 lacks the noted artifact line:\n%s", text)
		}
		js := runVerbJSON(t, "show", "1", "--json")
		if !strings.Contains(js, `"run:a.txt (run) — why it grounds"`) {
			t.Errorf("show 1 --json lacks the noted artifacts[] string:\n%s", js)
		}
		if !strings.Contains(text, "run:e.txt (run)\n") {
			t.Errorf("show 1 must print the artifact linked with --note \"\" bare:\n%s", text)
		}
		epic := showText(t, "epic", "show", "e")
		if !strings.Contains(epic, "run:b.txt (evidence)\n") || strings.Contains(epic, "run:b.txt (evidence) —") {
			t.Errorf("epic show e must print the un-noted artifact line bare:\n%s", epic)
		}
		if !strings.Contains(epic, "run:d.txt (evidence) — epic prose\n") {
			t.Errorf("epic show e lacks the noted artifact line:\n%s", epic)
		}
		if ejs := runVerbJSON(t, "epic", "show", "e", "--json"); !strings.Contains(ejs, `run:d.txt (evidence) — epic prose`) {
			t.Errorf("epic show e --json lacks the noted artifact line:\n%s", ejs)
		}
	})

	t.Run("a blank or control-character note is refused at the door", func(t *testing.T) {
		const trail = `SELECT (SELECT COUNT(*) FROM events) || '/' || (SELECT COUNT(*) FROM task_artifacts)`
		before := stored(trail)
		if code, _, msg := runVerbRefused(t, "link", "1", "run:c.txt", "--role", "run", "--note", "   "); code != 1 ||
			!strings.Contains(msg, "link --note was given but carries no text") {
			t.Errorf("blank note: exit %d, %q", code, msg)
		}
		if code, ecode, _ := runVerbRefused(t, "link", "1", "run:c.txt", "--role", "run", "--note", "a\x01b"); code != 1 ||
			ecode != codeControlChars {
			t.Errorf("control-character note: exit %d, code %q", code, ecode)
		}
		if got := stored(`SELECT COUNT(*) FROM artifacts WHERE relpath = 'c.txt'`); got != "0" {
			t.Errorf("a refused link seated %s artifacts rows; want 0", got)
		}
		if after := stored(trail); after != before {
			t.Errorf("events/task_artifacts counts moved from %s to %s across two refused links", before, after)
		}
	})
}

// showText dispatches one read and returns the text a caller reads on stdout.
func showText(t *testing.T, argv ...string) string {
	t.Helper()
	out, ok := runVerbEnv(t, argv...).Stdout.(*strings.Builder)
	if !ok {
		t.Fatal("runVerbEnv's stdout is not a strings.Builder")
	}
	return out.String()
}
