package verb

import (
	"encoding/json"
	"strings"
	"testing"
)

// TC-TASK-216: `list --story SID` beside `--epic` lists the tasks attributed
// to that story (amendment `list-filters-by-story`); it takes create's
// screens — S<number>, and an epic beside it — refused `usage`, and a story
// the epic does not hold is refused `not-found`; a `--json` row carries
// `story` on an attributed task and omits it otherwise.
func TestListFiltersByStory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)
	runVerb(t, verbEpic, verbCreate, "e", "--goal", "g")
	runVerb(t, verbEpic, "activate", "e")
	runVerb(t, verbStory, "add", "e", "--title", "one")
	runVerb(t, verbStory, "add", "e", "--title", "two")
	runVerb(t, verbCreate, "--title", "a", "--status", "OPEN", "--epic", "e", "--story", "S1")
	runVerb(t, verbCreate, "--title", "b", "--status", "OPEN", "--epic", "e", "--story", "S2")
	runVerb(t, verbCreate, "--title", "c", "--status", "OPEN", "--epic", "e", "--story", "S1")
	runVerb(t, verbCreate, "--title", "d", "--status", "OPEN", "--epic", "e")

	type row struct {
		Ref   string  `json:"ref"`
		Epic  string  `json:"epic"`
		Story *string `json:"story"`
	}
	decode := func(argv ...string) []row {
		t.Helper()
		var rows []row
		if err := json.Unmarshal([]byte(runVerbJSON(t, argv...)), &rows); err != nil {
			t.Fatalf("%v: %v", argv, err)
		}
		return rows
	}

	got := decode("list", "--epic", "e", "--story", "S1", "--json")
	refs := make([]string, 0, len(got))
	for _, r := range got {
		refs = append(refs, r.Ref)
		if r.Story == nil || *r.Story != "S1" {
			t.Errorf("%s: story = %v, want S1", r.Ref, r.Story)
		}
	}
	if strings.Join(refs, ",") != "#1,#3" {
		t.Errorf("list --story S1 = %v, want #1,#3", refs)
	}

	for _, r := range decode("list", "--epic", "e", "--json") {
		if r.Ref == "#4" && r.Story != nil {
			t.Errorf("#4 has no story, but its row carries story %q", *r.Story)
		}
		if r.Ref == "#2" && (r.Story == nil || *r.Story != "S2") {
			t.Errorf("#2: story = %v, want S2", r.Story)
		}
	}

	for _, c := range []struct {
		argv []string
		code string
	}{
		{[]string{"list", "--story", "S1"}, "usage"},
		{[]string{"list", "--epic", "e", "--story", "X1"}, "usage"},
		{[]string{"list", "--epic", "e", "--story", "S9"}, "not-found"},
	} {
		exit, code, msg := runVerbRefused(t, c.argv...)
		if exit != 1 || code != c.code {
			t.Errorf("%v: exit %d code %q (%s), want exit 1 code %q", c.argv, exit, code, msg, c.code)
		}
	}
}
