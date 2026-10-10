package load

import (
	_ "embed"
	"slices"

	"github.com/Spoloborota/selftracked/internal/configdomain"
)

// ddlV3 is DDL(3) FROZEN — a byte copy of internal/schema/ddl.sql as it
// stood when schema v4 was born, for the reason ddlV1's comment gives: §8.5
// byte-compares an old dump's DDL block against the canonical DDL for the
// dump's OWN version, so a historical DDL is a fossil and is never edited.
//
//go:embed ddl_v3.sql
var ddlV3 string

// tablesV3 is schema v3's whitelist and hydration spec, in the serializer's
// table order. v4 moved no column, so these equal the current lists; they
// are written out again for the reason tablesV1's comment gives — a
// historical spec shares no constant with any other version's.
//
//nolint:goconst // deliberate duplication — see tablesV1's comment
var tablesV3 = []TableSpec{
	{Name: metaTable, Columns: "key, value", OrderBy: "key", Where: "key <> 'active_verb'"},
	{Name: "path_dictionary", Columns: "class, scope, root, ephemeral, note", OrderBy: "class, scope"},
	{Name: "epics", Columns: "slug, goal, status, status_note, close_sweep, created_at", OrderBy: "slug"},
	{Name: "epic_criteria", Columns: "epic, seq, criterion, met, evidence, commits", OrderBy: "epic, seq"},
	{Name: "stories", Columns: "epic, id, title, status, dod, blocked", OrderBy: "epic, id"},
	{
		Name:    "tasks",
		Columns: "id, title, status, status_note, parked, dup_of, epic, story, created_at, updated_at",
		OrderBy: "id",
	},
	{Name: "task_links", Columns: "from_task, to_task, type, note", OrderBy: "from_task, to_task, type"},
	{
		Name:    "worklog",
		Columns: "epic, seq, story, date, state, commits, gate, review, corrects, note",
		OrderBy: "epic, seq",
	},
	{Name: "artifacts", Columns: "id, class, scope, relpath, archived, note", OrderBy: "id"},
	{Name: "task_artifacts", Columns: "task, artifact, role, note", OrderBy: "task, artifact"},
	{Name: "epic_artifacts", Columns: "epic, artifact, role, note", OrderBy: "epic, artifact"},
	{Name: "story_artifacts", Columns: "epic, story, artifact, role, note", OrderBy: "epic, story, artifact"},
	{Name: "events", Columns: "seq, at, entity, event, detail", OrderBy: "seq"},
}

func stepV3() Step {
	return Step{DDL: ddlV3, Tables: tablesV3, Transform: transformV3}
}

// transformV3 is T_3 — rows(3) → rows(4). v4 moved no table and no column:
// the version exists for the closed `meta` key set, which gains
// `tracker_branch`, and for the comment corrections a byte-compared DDL can
// take only at a version. T_3 seeds the key at the empty string, the
// unenforced default, exactly as `init` seeds it, so a migrated database and
// a fresh one carry the same rows.
func transformV3(c *Corpus) error {
	rows := c.Tables[metaTable]
	for _, row := range rows {
		if key, ok := metaRowKey(row); ok && key == configdomain.TrackerBranchKey {
			return nil
		}
	}
	rows = append(rows, []Literal{configdomain.TrackerBranchKey, ""})
	slices.SortStableFunc(rows, compareMetaKeys)
	c.Tables[metaTable] = rows
	return nil
}
