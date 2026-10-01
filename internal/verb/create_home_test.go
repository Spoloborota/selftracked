package verb

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// homeInstance seeds an instance with one registered non-ephemeral class
// whose root holds one real file — what a `home` link needs to exist.
func homeInstance(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, dir, "init")
	git(t, dir, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "seed")
	seedInstance(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "docs", "research"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "research", "home.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runVerb(t, verbPaths, "set", "research", "docs/research")
	return dir
}

// TC-TASK-211: `create --home` (amendment `r13-watches-the-standalone-task`)
// is `link <new id> <ref> --role home` run inside create's own write: one
// task, one live `home` link carrying no note, a `create` and a `link` event
// on the task, and R13 silent on it. The output is create's own, the new id
// alone. The flag restricts nothing: an epic-scoped task and a LABEL row
// take a home as `link` would give them one, and an empty value is the
// absent flag.
func TestCreateHomeSeatsTheLinkInTheSameWrite(t *testing.T) {
	dir := homeInstance(t)

	e := runVerbEnv(t, verbCreate, "--title", "standalone", "--status", "OPEN",
		"--note", "the status note", "--home", "research:home.md")
	if got := fmt.Sprint(e.Stdout); got != "#1\n" {
		t.Fatalf("create --home prints the new id alone; got %q", got)
	}

	db := openInstance(t, dir)
	for _, c := range []struct{ what, q, want string }{
		{"the task row", `SELECT COUNT(*) FROM tasks`, "1"},
		{"the home link", `SELECT role || '|' || note FROM task_artifacts WHERE task = 1`, "home|"},
		{"the artifact row carries no note", `SELECT relpath || '|' || note || '|' || archived FROM artifacts`, "home.md||0"},
		{
			"the create event", `SELECT detail FROM events WHERE entity = '#1' AND event = 'create'`,
			"standalone; note: the status note",
		},
		{"the link event", `SELECT detail FROM events WHERE entity = '#1' AND event = 'link'`, "home research:home.md"},
		{
			"create precedes link",
			`SELECT group_concat(event, ',') FROM (SELECT event FROM events WHERE entity = '#1' ORDER BY seq)`,
			"create,link",
		},
	} {
		if got := queryString(t, db, c.q); got != c.want {
			t.Errorf("%s: %q; want %q", c.what, got, c.want)
		}
	}
	assertDBGreen(t, db)
	if n := r13Count(t, dir); n != 0 {
		t.Errorf("R13 on the homed standalone task: %d advisories; want none", n)
	}

	runVerb(t, verbCreate, "--title", "no flag value", "--status", "OPEN", "--home", "")
	runVerb(t, verbEpic, verbCreate, "host", "--goal", "g")
	runVerb(t, verbCreate, "--title", "scoped", "--epic", "host", "--home", "research:home.md")
	runVerb(t, verbCreate, "--title", "marker", "--label", "--home", "research:home.md")
	db = openInstance(t, dir)
	for _, c := range []struct{ what, q, want string }{
		{"an empty --home links nothing", `SELECT COUNT(*) FROM task_artifacts WHERE task = 2`, "0"},
		{"an empty --home still creates", `SELECT title FROM tasks WHERE id = 2`, "no flag value"},
		{"an epic-scoped task takes a home", `SELECT role FROM task_artifacts WHERE task = 3`, "home"},
		{"a LABEL row takes a home", `SELECT role FROM task_artifacts WHERE task = 4`, "home"},
	} {
		if got := queryString(t, db, c.q); got != c.want {
			t.Errorf("%s: %q; want %q", c.what, got, c.want)
		}
	}
	if n := r13Count(t, dir); n != 1 {
		t.Errorf("R13 asks of the unhomed standalone task alone: %d advisories; want 1", n)
	}
}

// TC-TASK-212: a `--home` reference that refuses, refuses the WHOLE create —
// in `link`'s own §6.1 code and message, and with no task row, no artifact
// row and no event landed. The argv-shape refusals stand where `link` raises
// them, before the instance is opened and behind create's own screens.
func TestCreateHomeRefusalLandsNothing(t *testing.T) {
	dir := homeInstance(t)
	runVerb(t, verbPaths, "set", "run", "work/runs", "--ephemeral")
	before := queryString(t, openInstance(t, dir), `SELECT COUNT(*) FROM events`)

	for _, c := range []struct {
		name, home, code, fragment string
	}{
		{"an unregistered class", "ghost:home.md", "not-found", `no registered root for class "ghost"`},
		{"a dangling non-ephemeral path", "research:absent.md", "not-found", "file not found"},
		{"a path escaping its root", "research:../escape.md", "containment", "escapes the research root"},
		{"a glyph the projection escapes", "research:a<b.md", "usage", "§4 refuses < and &"},
		{"a token that is no artifact reference", "home.md", "usage", "is not a class[@scope]:relpath artifact reference"},
		{"a blank value", "   ", "usage", "is not a class[@scope]:relpath artifact reference"},
		{"a control character", "research:a\x01b.md", "control-chars", "class[@scope]:relpath contains a control character"},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, code, msg := runVerbRefused(t, verbCreate, "--title", "never lands", "--status", "OPEN", "--home", c.home)
			if status != refusal || code != c.code || !strings.Contains(msg, c.fragment) {
				t.Fatalf("create --home %q: exit %d code %q message %q; want exit %d code %q naming %q",
					c.home, status, code, msg, refusal, c.code, c.fragment)
			}
			db := openInstance(t, dir)
			for _, q := range []string{
				`SELECT COUNT(*) FROM tasks`, `SELECT COUNT(*) FROM artifacts`, `SELECT COUNT(*) FROM task_artifacts`,
			} {
				if n := queryString(t, db, q); n != "0" {
					t.Errorf("a refused create --home must land nothing; %q returned %s", q, n)
				}
			}
			if n := queryString(t, db, `SELECT COUNT(*) FROM events`); n != before {
				t.Errorf("a refused create --home must log nothing; events went %s → %s", before, n)
			}
		})
	}

	// The same seven are `link`'s own: one spot check that the two doors
	// answer one reference identically.
	runVerb(t, verbCreate, "--title", "a task to link from")
	_, linkCode, linkMsg := runVerbRefused(t, "link", "1", "ghost:home.md", "--role", "home")
	_, createCode, createMsg := runVerbRefused(t, verbCreate, "--title", "t", "--home", "ghost:home.md")
	if linkCode != createCode || linkMsg != createMsg {
		t.Errorf("create --home and link disagree on one reference: %q %q against %q %q",
			createCode, createMsg, linkCode, linkMsg)
	}

	// create's own screens come first: a call wrong both ways answers for
	// the flag create itself owns.
	_, code, msg := runVerbRefused(t, verbCreate, "--title", "t", "--status", "DONE", "--home", "home.md")
	if !strings.Contains(msg, "create cannot produce status") {
		t.Errorf("a bad --status beside a bad --home: code %q (%s); want create's own status refusal", code, msg)
	}

	// An ephemeral class is existence-exempt at this door as at `link`.
	runVerb(t, verbCreate, "--title", "scratch", "--home", "run:not-yet-written.txt")
}

// TC-ALINK-24: the two doors share insertLink's order of refusals — a pair
// `create --home` seated is the existing pair a later `link` meets.
func TestCreateHomeThenLinkMeetsTheExistingPair(t *testing.T) {
	homeInstance(t)
	runVerb(t, verbCreate, "--title", "homed", "--status", "OPEN", "--home", "research:home.md")
	status, code, msg := runVerbRefused(t, "link", "1", "research:home.md", "--role", "home")
	want := `#1 is already linked to research:home.md with role "home"`
	if status != refusal || code != "constraint" || !strings.Contains(msg, want) {
		t.Fatalf("link on the pair create --home seated: exit %d code %q message %q; want a refusal naming %q",
			status, code, msg, want)
	}
}
