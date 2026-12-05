package verb

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// TC-STORY-123: every story transition takes the story's reference
// `epic:SLUG/SID` as one positional with the effect of the pair `SLUG SID`
// (amendment `the-tool-meets-the-agents-guesses`). Two epics walk the same
// lifecycle, one spelled each way, and end in the same states; a single
// token that is not a story reference keeps the arity refusal.
func TestStoryVerbsTakeTheOneTokenReference(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	for _, slug := range []string{"tok", "pair"} {
		runVerb(t, verbEpic, verbCreate, slug, "--goal", "g")
		runVerb(t, verbEpic, "activate", slug)
		runVerb(t, verbStory, "add", slug, "--title", "one")
		runVerb(t, verbStory, "add", slug, "--title", "two")
	}
	steps := [][]string{
		{"ready"},
		{"start"},
		{"block", "--reason", "r"},
		{"unblock", "--resolution", "x"},
		{"start"},
		{"done", "--commits", "abc1234", "--gate", "g"},
	}
	for _, sid := range []string{"S1", "S2"} {
		for i, step := range steps {
			if sid == "S2" && i > 0 {
				break
			}
			runVerb(t, append([]string{verbStory, step[0], "epic:tok/" + sid}, step[1:]...)...)
			runVerb(t, append([]string{verbStory, step[0], "pair", sid}, step[1:]...)...)
		}
	}
	runVerb(t, verbStory, "dissolve", "epic:tok/S2", "--why", "w")
	runVerb(t, verbStory, "dissolve", "pair", "S2", "--why", "w")

	status := func(r string) string {
		t.Helper()
		var doc struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal([]byte(runVerbJSON(t, "show", r, "--json")), &doc); err != nil {
			t.Fatalf("show %s: %v", r, err)
		}
		return doc.Status
	}
	for _, sid := range []string{"S1", "S2"} {
		if a, b := status("epic:tok/"+sid), status("epic:pair/"+sid); a != b {
			t.Errorf("%s: one-token spelling ended %s, the pair %s", sid, a, b)
		}
	}
	if got := status("epic:tok/S1"); got != "DONE" {
		t.Errorf("epic:tok/S1 = %s, want DONE", got)
	}

	if refs := runVerbJSON(t, "help", "refs"); !strings.Contains(refs, "epic:SLUG/SID in its place") {
		t.Errorf("help refs does not name the one-token story form:\n%s", refs)
	}
	for _, bad := range []string{"epic:tok", "epic:tok/", "tok/S1", "epic:tok/S1/x"} {
		if exit, code, msg := runVerbRefused(t, verbStory, "ready", bad); exit != 2 || code != "usage" {
			t.Errorf("story ready %q: exit %d code %q (%s), want the arity refusal", bad, exit, code, msg)
		}
	}
}

// TC-STORY-124: `story show SLUG SID` prints what `show epic:SLUG/SID`
// prints, in text and `--json`, and writes nothing.
func TestStoryShowIsShow(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbEpic, verbCreate, "e", "--goal", "g")
	runVerb(t, verbStory, "add", "e", "--title", "one")
	dump := readDerived(t, filepath.Join(dir, ".selftracked", "dump.sql"))

	for _, form := range [][]string{{"e", "S1"}, {"epic:e/S1"}} {
		for _, asJSON := range []bool{false, true} {
			want := append([]string{"show", "epic:e/S1"}, jsonFlag(asJSON)...)
			got := append(append([]string{verbStory, "show"}, form...), jsonFlag(asJSON)...)
			if a, b := runVerbJSON(t, got...), runVerbJSON(t, want...); a != b {
				t.Errorf("%v printed %q; show prints %q", got, a, b)
			}
		}
	}
	if readDerived(t, filepath.Join(dir, ".selftracked", "dump.sql")) != dump {
		t.Error("story show changed the dump")
	}
}

// TC-TASK-217: the `list --status` refusal names the way for the values
// agents pass there — a story's status, a parking state, another tracker's
// word — after the task vocabulary.
func TestListStatusRefusalNamesTheWay(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	for _, v := range []string{"IN-PROGRESS", "PARKED", "TODO"} {
		exit, code, msg := runVerbRefused(t, "list", "--status", v)
		if exit != 1 || code != "usage" {
			t.Errorf("list --status %s: exit %d code %q, want exit 1 usage", v, exit, code)
		}
		for _, way := range []string{"strk epic show SLUG", "--parked", "strk ready"} {
			if !strings.Contains(msg, way) {
				t.Errorf("list --status %s: the refusal does not name %q: %s", v, way, msg)
			}
		}
	}
}

// TC-TASK-218: a `set-status` target outside the task vocabulary is refused
// naming the story verbs and `park`.
func TestSetStatusRefusalNamesTheWay(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbCreate, "--title", "a", "--status", "OPEN")
	exit, code, msg := runVerbRefused(t, "set-status", "1", "IN-PROGRESS")
	if exit != 1 || code != "constraint" {
		t.Errorf("set-status 1 IN-PROGRESS: exit %d code %q, want exit 1 constraint", exit, code)
	}
	for _, way := range []string{"strk story start SLUG SID", "strk park ID"} {
		if !strings.Contains(msg, way) {
			t.Errorf("the refusal does not name %q: %s", way, msg)
		}
	}
}

func jsonFlag(on bool) []string {
	if on {
		return []string{"--json"}
	}
	return nil
}
