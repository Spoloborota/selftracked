package load_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// storyTaskDump serializes a database holding a task that carries its story
// (schema version 3's tasks.story, a foreign key to stories).
func storyTaskDump(t *testing.T) string {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "src.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('e', 'goal', 'ACTIVE', 'd')`,
		`INSERT INTO stories (epic, id, title) VALUES ('e', 'S1', 't')`,
		`INSERT INTO tasks (title, epic, story, created_at, updated_at) VALUES ('t', 'e', 'S1', 'd', 'd')`,
		`INSERT INTO events (at, entity, event) VALUES ('d', '#1', 'create')`,
	} {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// TC-LOAD-39: a dump holding a task that carries its story loads and
// re-dumps byte-equal — the serializer emits stories before tasks, so the
// loader's file-order replay with foreign keys on meets the parent first —
// and a task naming a story the dump does not hold is refused at its own
// insert, the tasks row named.
func TestATaskCarryingItsStoryRebuilds(t *testing.T) {
	t.Parallel()

	t.Run("task-carrying-its-story-loads", func(t *testing.T) {
		t.Parallel()
		text := storyTaskDump(t)
		db := buildFrom(t, []byte(text))
		again, err := dump.Serialize(t.Context(), db)
		if err != nil {
			t.Fatal(err)
		}
		if string(again) != text {
			t.Fatal("load → re-dump is not byte-identical")
		}
	})

	t.Run("dangling-story-reference-refused", func(t *testing.T) {
		t.Parallel()
		lines := strings.Split(storyTaskDump(t), "\n")
		tampered := false
		for i, line := range lines {
			if strings.HasPrefix(line, "INSERT INTO tasks ") && strings.Contains(line, "'S1'") {
				lines[i] = strings.Replace(line, "'S1'", "'S9'", 1)
				tampered = true
			}
		}
		if !tampered {
			t.Fatal("tasks row carrying 'S1' not found to tamper")
		}
		wantRefused(t, []byte(restamped(strings.Join(lines, "\n"))),
			"tasks row: constraint failed: FOREIGN KEY constraint failed")
	})
}
