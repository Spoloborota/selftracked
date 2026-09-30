package load

import (
	"errors"
	"testing"
)

// TestCarriedDodFoldsTheRetiredColumns pins design point 2 of amendment
// `stories-link-their-artifacts` case by case: a non-empty
// `consumes`/`produces` pair becomes one `inputs: …; outputs: …` line, an
// empty half is omitted with its label, and a non-empty `dod` keeps its text
// with the line appended behind ` --- `.
func TestCarriedDodFoldsTheRetiredColumns(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, dod, cons, prod, want string
	}{
		{name: "all empty", want: ""},
		{name: "dod alone is kept", dod: "go test ./...", want: "go test ./..."},
		{name: "both halves", cons: "C", prod: "P", want: "inputs: C; outputs: P"},
		{name: "inputs alone", cons: "C", want: "inputs: C"},
		{name: "outputs alone", prod: "P", want: "outputs: P"},
		{name: "appended to a dod", dod: "D", cons: "C", prod: "P", want: "D --- inputs: C; outputs: P"},
		{name: "outputs alone appended to a dod", dod: "D", prod: "P", want: "D --- outputs: P"},
		// "Blank" in the amendment is the empty string: a whitespace-only
		// dod is text, kept, and the line goes behind it (§6.1's trimmed
		// blank is a flag-door rule and stands nowhere else).
		{name: "a whitespace-only dod is kept", dod: "  ", cons: "C", want: "   --- inputs: C"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := carriedDod(tc.dod, tc.cons, tc.prod)
			if err != nil {
				t.Fatalf("carriedDod: %v", err)
			}
			if got != tc.want {
				t.Errorf("carriedDod(%q, %q, %q) = %q, want %q", tc.dod, tc.cons, tc.prod, got, tc.want)
			}
		})
	}
}

// TestCarriedDodRefusesANonTextValue pins the refusal of a value DDL(2)'s
// TEXT NOT NULL columns could never have held: it is not stringified.
func TestCarriedDodRefusesANonTextValue(t *testing.T) {
	t.Parallel()

	for _, vals := range [][3]Literal{
		{nil, "", ""},
		{"", int64(1), ""},
		{"", "", nil},
	} {
		if _, err := carriedDod(vals[0], vals[1], vals[2]); !errors.Is(err, errV2Row) {
			t.Errorf("carriedDod(%#v) error = %v, want errV2Row", vals, err)
		}
	}
}

// TestTransformV2ReshapesTheThreeTables pins T_2's three rewrites on one
// row each: `tasks.story` inserted NULL right after `epic`,
// `epic_criteria.commits` appended empty, and the story row two values
// narrower with the fold in `dod`'s place.
func TestTransformV2ReshapesTheThreeTables(t *testing.T) {
	t.Parallel()

	c := &Corpus{Tables: map[string][][]Literal{
		"tasks":         {{int64(1), "t", "OPEN", "", "", nil, "e", "c", "u"}},
		"epic_criteria": {{"e", int64(1), "crit", int64(1), "ev"}},
		"stories":       {{"e", "S1", "title", "DONE", "D", "C", "P", ""}},
	}}
	if err := transformV2(c); err != nil {
		t.Fatalf("transformV2: %v", err)
	}

	task := c.Tables["tasks"][0]
	if len(task) != v2TasksWidth+1 || task[v2TasksEpicCol] != "e" || task[v2TasksEpicCol+1] != nil ||
		task[v2TasksEpicCol+2] != "c" {
		t.Errorf("tasks row = %#v, want `story` NULL right after `epic`", task)
	}
	crit := c.Tables["epic_criteria"][0]
	if len(crit) != v2CriteriaWidth+1 || crit[v2CriteriaWidth] != "" {
		t.Errorf("epic_criteria row = %#v, want `commits` appended empty", crit)
	}
	story := c.Tables["stories"][0]
	want := []Literal{"e", "S1", "title", "DONE", "D --- inputs: C; outputs: P", ""}
	if len(story) != len(want) {
		t.Fatalf("stories row = %#v, want %#v", story, want)
	}
	for i := range want {
		if story[i] != want[i] {
			t.Errorf("stories row = %#v, want %#v", story, want)
			break
		}
	}
}

// TestTransformV2RefusesARowOfTheWrongWidth pins the width guard on each of
// the three tables: a row the v2 grammar would not have produced is refused
// as errV2Row, never reshaped.
func TestTransformV2RefusesARowOfTheWrongWidth(t *testing.T) {
	t.Parallel()

	for _, table := range []string{"tasks", "epic_criteria", "stories"} {
		c := &Corpus{Tables: map[string][][]Literal{table: {{"too", "narrow"}}}}
		if err := transformV2(c); !errors.Is(err, errV2Row) {
			t.Errorf("%s: transformV2 error = %v, want errV2Row", table, err)
		}
	}
}
