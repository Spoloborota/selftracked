package load

import (
	_ "embed"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/configdomain"
)

// ddlV1 is DDL(1) FROZEN as a compiled-in artifact — a byte copy of
// internal/schema/ddl.sql as it stood when schema v2 was born. It is a
// second file rather than a derivation of the live DDL on purpose: §8.5
// byte-compares an old dump's DDL block against the canonical DDL for the
// dump's OWN version, and a "derive it from the current DDL" shortcut would
// make that gate compare a value against itself. A historical version's DDL
// never changes again, so this file is a fossil and is never edited.
//
//go:embed ddl_v1.sql
var ddlV1 string

// metaTable is the `meta` table's name, and metaRowWidth its column count —
// the two facts several places in this package restate. They live here
// because this file is where the corpus-level `meta` surgery happens.
const (
	metaTable    = "meta"
	metaRowWidth = 2
)

// tablesV1 is schema v1's whitelist and hydration spec in one artifact: the
// serializer's exact column list per table and the full-PK ORDER BY dumps
// are written in. No table's column list changed between v1 and v2 — DDL(2)
// differs from DDL(1) in one trigger's WHEN clause and one comment block —
// so these lists are identical to expectedColumns; they are written out
// rather than aliased because a historical spec must not move when the
// current one does: sharing a constant with the CURRENT whitelist is exactly
// the coupling this file exists to prevent, since a constant edited for a
// future version would silently rewrite v1's frozen one.
//
//nolint:goconst // deliberate duplication — see the paragraph above
var tablesV1 = []TableSpec{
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

// stepV1 is the FIRST entry the §8.6 registry has ever carried. The machinery
// was built at v0 and left empty on purpose ("the first Step is written when
// version 2 exists"); this is that moment. Steps is still a mutable map, so
// the synthetic entries tests install on unused keys keep working.
func stepV1() Step {
	return Step{DDL: ddlV1, Tables: tablesV1, Transform: transformV1}
}

// transformV1 is T_1 — rows(1) → rows(2) — and it does exactly one thing:
// it appends the six `adopt.*` `meta` rows at the EMPTY seed and re-sorts
// the `meta` table's rows by key.
//
// The re-sort is neither optional nor cosmetic. §8.6 requires transforms to
// emit rows in serializer PK order, the serializer orders `meta` by `key`,
// and `adopt.binary_channel` sorts BEFORE `events_archived_through` — so a
// naive append lands six rows in the wrong position. `meta` carries no
// INSERT-firing gate, so the rebuild does not abort on it: it simply
// produces a database whose next dump differs from the expected one for a
// reason no gate would explain.
//
// Nothing else is transformed. DDL(2)'s two edits are schema text, not rows;
// the trigger edit is a BEFORE UPDATE trigger, so no existing row is
// re-judged by the rebuild's INSERTs; and the v2 header's body digest is the
// serializer's, not a row's.
func transformV1(c *Corpus) error {
	rows := c.Tables[metaTable]
	present := make(map[string]bool, len(rows))
	for _, row := range rows {
		if len(row) == metaRowWidth {
			if key, ok := row[0].(string); ok {
				present[key] = true
			}
		}
	}
	for _, key := range configdomain.AdoptKeys {
		if present[key] {
			continue
		}
		rows = append(rows, []Literal{key, ""})
	}
	slices.SortStableFunc(rows, compareMetaKeys)
	c.Tables[metaTable] = rows
	return nil
}

// compareMetaKeys orders two `meta` corpus rows the way the serializer's
// `ORDER BY key` does. A row whose first value is not a string cannot reach
// here — the column is TEXT and the parser's literal grammar is closed —
// and is ordered last rather than panicking, because a transform that dies
// on an impossible row is a transform that turns a parser bug into a crash.
func compareMetaKeys(a, b []Literal) int {
	ka, oka := metaRowKey(a)
	kb, okb := metaRowKey(b)
	switch {
	case oka && okb:
		return strings.Compare(ka, kb)
	case oka:
		return -1
	case okb:
		return 1
	}
	return 0
}

func metaRowKey(row []Literal) (string, bool) {
	if len(row) == 0 {
		return "", false
	}
	k, ok := row[0].(string)
	return k, ok
}
