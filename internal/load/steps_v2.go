package load

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

// ddlV2 is DDL(2) FROZEN — a byte copy of internal/schema/ddl.sql as it
// stood when schema v3 was born, for the reason ddlV1's comment gives: §8.5
// byte-compares an old dump's DDL block against the canonical DDL for the
// dump's OWN version, so a historical DDL is a fossil and is never edited.
//
//go:embed ddl_v2.sql
var ddlV2 string

// tablesV2 is schema v2's whitelist and hydration spec. v2 kept v1's column
// lists, so these equal tablesV1's; they are written out again for the
// reason tablesV1's comment gives — a historical spec shares no constant
// with any other version's.
//
//nolint:goconst // deliberate duplication — see tablesV1's comment
var tablesV2 = []TableSpec{
	{Name: metaTable, Columns: "key, value", OrderBy: "key", Where: "key <> 'active_verb'"},
	{Name: "path_dictionary", Columns: "class, scope, root, ephemeral, note", OrderBy: "class, scope"},
	{Name: "epics", Columns: "slug, goal, status, status_note, close_sweep, created_at", OrderBy: "slug"},
	{Name: "epic_criteria", Columns: "epic, seq, criterion, met, evidence", OrderBy: "epic, seq"},
	{
		Name:    "tasks",
		Columns: "id, title, status, status_note, parked, dup_of, epic, created_at, updated_at",
		OrderBy: "id",
	},
	{Name: "task_links", Columns: "from_task, to_task, type, note", OrderBy: "from_task, to_task, type"},
	{Name: "stories", Columns: "epic, id, title, status, dod, consumes, produces, blocked", OrderBy: "epic, id"},
	{
		Name:    "worklog",
		Columns: "epic, seq, story, date, state, commits, gate, review, corrects, note",
		OrderBy: "epic, seq",
	},
	{Name: "artifacts", Columns: "id, class, scope, relpath, archived, note", OrderBy: "id"},
	{Name: "task_artifacts", Columns: "task, artifact, role, note", OrderBy: "task, artifact"},
	{Name: "epic_artifacts", Columns: "epic, artifact, role, note", OrderBy: "epic, artifact"},
	{Name: "events", Columns: "seq, at, entity, event, detail", OrderBy: "seq"},
}

func stepV2() Step {
	return Step{DDL: ddlV2, Tables: tablesV2, Transform: transformV2}
}

// The v2 row widths and the positions T_2 reads, named once so the three
// table rewrites below state what they touch.
const (
	v2TasksWidth    = 9
	v2TasksEpicCol  = 6 // `story` is inserted right after `epic`
	v2CriteriaWidth = 5
	v2StoriesWidth  = 8
	v2StoriesDod    = 4
	v2StoriesCons   = 5
	v2StoriesProd   = 6
	v3StoriesWidth  = v2StoriesWidth - 2 // `consumes` and `produces` leave
)

// errV2Row is a v2 corpus row T_2 cannot read: a width or a value type the
// v2 grammar would never have produced. MigrateCorpus wraps it as a refusal.
var errV2Row = errors.New("unreadable v2 row")

// transformV2 is T_2 — rows(2) → rows(3) — the schema-review pack's one
// shared migration (docs/research/2026-09-07-schema-bump-amendment-pack.md
// §3). It does three things and nothing else:
//
//   - `tasks` gains `story`, NULL on every row: the prose references a task
//     makes to its story are not backfilled, their provenance being
//     unverifiable (amendment `tasks-carry-their-story`);
//   - `epic_criteria` gains `commits`, empty on every row (amendment
//     `criteria-carry-their-commits`);
//   - `stories` drops `consumes` and `produces`: a non-empty pair is carried
//     into the story's `dod` as one `inputs: …; outputs: …` line, appended
//     behind a ` --- ` separator to a non-empty `dod`, an empty half omitted
//     with its label, and never parsed into `story_artifacts` rows, which
//     the migration leaves empty (amendment `stories-link-their-artifacts`).
//
// No row moves, so every table keeps serializer PK order.
func transformV2(c *Corpus) error {
	tasks := c.Tables["tasks"]
	for i, row := range tasks {
		if len(row) != v2TasksWidth {
			return fmt.Errorf("%w: tasks row %d: %d values, want %d", errV2Row, i, len(row), v2TasksWidth)
		}
		out := make([]Literal, 0, v2TasksWidth+1)
		out = append(out, row[:v2TasksEpicCol+1]...)
		out = append(out, nil)
		out = append(out, row[v2TasksEpicCol+1:]...)
		tasks[i] = out
	}

	criteria := c.Tables["epic_criteria"]
	for i, row := range criteria {
		if len(row) != v2CriteriaWidth {
			return fmt.Errorf("%w: epic_criteria row %d: %d values, want %d", errV2Row, i, len(row), v2CriteriaWidth)
		}
		criteria[i] = append(row[:v2CriteriaWidth:v2CriteriaWidth], "")
	}

	stories := c.Tables["stories"]
	for i, row := range stories {
		if len(row) != v2StoriesWidth {
			return fmt.Errorf("%w: stories row %d: %d values, want %d", errV2Row, i, len(row), v2StoriesWidth)
		}
		dod, err := carriedDod(row[v2StoriesDod], row[v2StoriesCons], row[v2StoriesProd])
		if err != nil {
			return fmt.Errorf("stories row %d: %w", i, err)
		}
		out := make([]Literal, 0, v3StoriesWidth)
		out = append(out, row[:v2StoriesDod]...)
		out = append(out, dod)
		out = append(out, row[v2StoriesProd+1:]...)
		stories[i] = out
	}
	return nil
}

// carriedDod folds a story's `consumes`/`produces` into its `dod` by
// design point 2 of amendment `stories-link-their-artifacts`. The three
// columns are TEXT NOT NULL in DDL(2), so a non-string value is a corpus
// the parser should never have produced, and is refused rather than
// stringified.
func carriedDod(dodV, consV, prodV Literal) (string, error) {
	dod, ok1 := dodV.(string)
	cons, ok2 := consV.(string)
	prod, ok3 := prodV.(string)
	if !ok1 || !ok2 || !ok3 {
		return "", fmt.Errorf("%w: dod/consumes/produces must be text", errV2Row)
	}
	var halves []string
	if cons != "" {
		halves = append(halves, "inputs: "+cons)
	}
	if prod != "" {
		halves = append(halves, "outputs: "+prod)
	}
	if len(halves) == 0 {
		return dod, nil
	}
	line := strings.Join(halves, "; ")
	if dod == "" {
		return line, nil
	}
	return dod + " --- " + line, nil
}
