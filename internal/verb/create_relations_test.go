package verb

import (
	"fmt"
	"testing"
)

// TC-TASK-213: `create --depends <id>... --relates <id>...` (amendment
// `create-records-its-relations`) is `rel add <new> depends|relates <id>` run
// inside create's own write: the edges land with the task, one `rel` event
// each after the `create` event, depends first, and the new task stays off
// ready while a depends target is open.
func TestCreateRecordsItsRelations(t *testing.T) {
	dir := homeInstance(t)
	runVerb(t, verbCreate, "--title", "a", "--status", "OPEN")
	runVerb(t, verbCreate, "--title", "b", "--status", "OPEN")

	e := runVerbEnv(t, verbCreate, "--title", "c", "--status", "OPEN",
		"--relates", "1", "--depends", "1", "--depends", "#2")
	if got := fmt.Sprint(e.Stdout); got != "#3\n" {
		t.Fatalf("create with relations prints the new id alone; got %q", got)
	}

	db := openInstance(t, dir)
	for _, c := range []struct{ what, q, want string }{
		{
			"the edges",
			`SELECT group_concat(type || to_task, ',') FROM
			   (SELECT * FROM task_links WHERE from_task = 3 ORDER BY type, to_task)`,
			"depends1,depends2,relates1",
		},
		{
			"create precedes its rel events, depends first",
			`SELECT group_concat(detail, ',') FROM (SELECT detail FROM events WHERE entity = '#3' ORDER BY seq)`,
			"c,add depends #1,add depends #2,add relates #1",
		},
		{"off ready while a depends target is open", `SELECT COUNT(*) FROM v_ready WHERE id = 3`, "0"},
	} {
		var got string
		if err := db.QueryRow(c.q).Scan(&got); err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.what, got, c.want)
		}
	}
}

// TC-TASK-214: an edge `rel add` would refuse refuses the whole `create` —
// a missing target, a LABEL target of depends, the same edge named twice —
// and no task row or edge lands; a malformed id is refused as usage at exit 1,
// where `rel add` refuses it; an empty occurrence is the absent flag.
func TestCreateRelationRefusalLandsNoTask(t *testing.T) {
	dir := homeInstance(t)
	runVerb(t, verbCreate, "--title", "a", "--status", "OPEN")
	runVerb(t, verbCreate, "--title", "tag", "--label")

	for _, c := range []struct {
		what string
		args []string
		code string
	}{
		{"a missing target", []string{"--depends", "99"}, "not-found"},
		{"a LABEL target of depends", []string{"--depends", "2"}, "bad-target"},
		{"the same edge twice", []string{"--relates", "1", "--relates", "1"}, "constraint"},
		{"a malformed id", []string{"--depends", "x"}, "usage"},
	} {
		args := append([]string{verbCreate, "--title", "new", "--status", "OPEN"}, c.args...)
		if status, code, msg := runVerbRefused(t, args...); status != refusal || code != c.code {
			t.Errorf("%s: want exit %d code %q, got exit %d code %q (%s)", c.what, refusal, c.code, status, code, msg)
		}
	}
	// An empty occurrence is §6.1's absent flag: the task lands with no edge.
	runVerb(t, verbCreate, "--title", "plain", "--status", "OPEN", "--depends", "")
	if n := queryString(t, openInstance(t, dir), `SELECT COUNT(*) FROM task_links WHERE from_task = 3`); n != "0" {
		t.Errorf("an empty --depends seated %s edges, want 0", n)
	}
	if n := queryString(t, openInstance(t, dir), `SELECT COUNT(*) FROM tasks`); n != "3" {
		t.Errorf("a refused create landed a task row: %s tasks, want 3 (two seeds and the plain one)", n)
	}
	if n := queryString(t, openInstance(t, dir), `SELECT COUNT(*) FROM task_links`); n != "0" {
		t.Errorf("a refused create left %s edges, want 0", n)
	}
}

// TestCreateSeatsTheHomeThePlacementAndTheRelations: one create given
// `--home`, `--epic`, `--story`, `--depends` and `--relates` lands all five.
func TestCreateSeatsTheHomeThePlacementAndTheRelations(t *testing.T) {
	dir := homeInstance(t)
	runVerb(t, verbEpic, verbCreate, "host", "--goal", "g")
	runVerb(t, verbStory, "add", "host", "--title", "one")
	runVerb(t, verbCreate, "--title", "a", "--status", "OPEN")
	runVerb(t, verbCreate, "--title", "b", "--status", "OPEN")
	runVerb(t, verbCreate, "--title", "c", "--status", "OPEN", "--home", "research:home.md",
		"--epic", "host", "--story", "S1", "--depends", "1", "--relates", "2")

	db := openInstance(t, dir)
	for _, c := range []struct{ what, q, want string }{
		{
			"the home link",
			`SELECT l.role || ' ' || a.class || ':' || a.relpath
			   FROM task_artifacts l JOIN artifacts a ON a.id = l.artifact WHERE l.task = 3`,
			"home research:home.md",
		},
		{"the epic and the story", `SELECT epic || '/' || story FROM tasks WHERE id = 3`, "host/S1"},
		{
			"the edges",
			`SELECT group_concat(type || to_task, ',') FROM
			   (SELECT * FROM task_links WHERE from_task = 3 ORDER BY type, to_task)`,
			"depends1,relates2",
		},
	} {
		if got := queryString(t, db, c.q); got != c.want {
			t.Errorf("%s: got %q, want %q", c.what, got, c.want)
		}
	}
}
