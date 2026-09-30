package rules

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// r17Repair is the clause every R17 finding carries, per R16's convention
// that a finding states what can and cannot clear it (§7). No verb can
// produce this state — that is the rule's subject — so the repair is named
// at the source, and both branches are stated because for a permanent
// identifier (a slug, §4) the first one does not exist.
const r17Repair = "no verb wrote this value — it arrived through `load` or raw SQL; " +
	"repair it at the source: re-write it through its owning verb where one exists, " +
	"else repair the corpus and re-import, or repair the dump and `load --force`"

// colSeq is the one column name this table shares with rules.go's own
// literals; spelling it once keeps a schema-mirroring table from reading as a
// magic string elsewhere.
const colSeq = "seq"

// ruleR17 is the name every finding here carries. One rule, every clause
// section 7 lists, one spelling.
const ruleR17 = "R17"

// textCol is one column R17 reads. Every column is scanned for §8.1's two
// rules — UTF-8 validity and the control set; `ident` is set only on the
// columns §4 gives a grammar or a bound, and `quote` is how far a finding
// about this column may quote it — §11.1's identifier bound, so a report
// never reproduces the flood it detects.
type textCol struct {
	name  string
	quote int
	ident func(string) (string, bool)
}

// textScan is one table's scan: the columns that locate a row in a finding,
// the sentence that renders them, and the text columns to judge.
type textScan struct {
	table string
	keys  []string
	label string
	cols  []textCol
}

// textScans covers every TEXT column of §5's schema.
//
// the repeated names into constants turns every row into indirection. The closed-vocabulary
// columns (status, state, role, event, type) are scanned with the rest: they
// carry CHECKs that no control character can pass, and listing them costs one
// column in a statement already reading the row.
//
//nolint:goconst // a column-name table reads as the schema it mirrors; hoisting
var textScans = []textScan{
	{table: "meta", keys: []string{"key"}, label: "meta row %q", cols: []textCol{
		{name: "key"}, {name: "value"},
	}},
	{table: "path_dictionary", keys: []string{"class", "scope"}, label: "path (%q, %q)", cols: []textCol{
		{name: "class", quote: textrules.ClassMax, ident: bound("class", textrules.ClassMax)},
		{name: "scope", quote: textrules.ScopeMax, ident: bound("scope", textrules.ScopeMax)},
		{name: "root", quote: textrules.PathRootMax, ident: bound("root", textrules.PathRootMax)},
		{name: "note"},
	}},
	{table: "epics", keys: []string{"slug"}, label: "epic %q", cols: []textCol{
		{name: "slug", quote: textrules.SlugMax, ident: slugDefect},
		{name: "goal"},
		{name: "status"},
		{name: "status_note"},
		{name: "close_sweep", quote: textrules.SlugMax, ident: dayOnlyDefect},
		{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect},
	}},
	{table: "epic_criteria", keys: []string{"epic", colSeq}, label: "epic %q criterion %s", cols: []textCol{
		{name: "epic"}, {name: "criterion"}, {name: "evidence"}, {name: "commits"},
	}},
	{table: "tasks", keys: []string{"id"}, label: "task #%s", cols: []textCol{
		{name: "title"},
		{name: "status"},
		{name: "status_note"},
		{name: "parked"},
		{name: "epic"},
		{name: "story"},
		{name: "created_at", quote: textrules.SlugMax, ident: canonTimeDefect},
		{name: "updated_at", quote: textrules.SlugMax, ident: canonTimeDefect},
	}},
	{
		table: "task_links", keys: []string{"from_task", "to_task", "type"},
		label: "task link #%s→#%s (%q)", cols: []textCol{
			{name: "type"}, {name: "note"},
		},
	},
	{table: "stories", keys: []string{"epic", "id"}, label: "story %q/%q", cols: []textCol{
		{name: "epic"},
		{name: "id", quote: textrules.StoryIDMax, ident: storyIDDefect},
		{name: "title"},
		{name: "status"},
		{name: "dod"},
		{name: "blocked"},
	}},
	{table: "worklog", keys: []string{"epic", colSeq}, label: "worklog %q/%s", cols: []textCol{
		{name: "epic"},
		{name: "story"},
		{name: "date", quote: textrules.SlugMax, ident: canonTimeDefect},
		{name: "state"},
		{name: "commits"},
		{name: "gate"},
		{name: "review"},
		{name: "note"},
	}},
	{table: "artifacts", keys: []string{"id"}, label: "artifact %s", cols: []textCol{
		{name: "class", quote: textrules.ClassMax, ident: bound("class", textrules.ClassMax)},
		{name: "scope", quote: textrules.ScopeMax, ident: bound("scope", textrules.ScopeMax)},
		{name: "relpath", quote: textrules.RelpathMax, ident: bound("relpath", textrules.RelpathMax)},
		{name: "note"},
	}},
	{
		table: "task_artifacts", keys: []string{"task", "artifact"},
		label: "task #%s ↔ artifact %s", cols: []textCol{
			{name: "role"}, {name: "note"},
		},
	},
	{
		table: "epic_artifacts", keys: []string{"epic", "artifact"},
		label: "epic %q ↔ artifact %s", cols: []textCol{
			{name: "epic"}, {name: "role"}, {name: "note"},
		},
	},
	{
		table: "story_artifacts", keys: []string{"epic", "story", "artifact"},
		label: "story %q/%q ↔ artifact %s", cols: []textCol{
			{name: "epic"}, {name: "story"}, {name: "role"}, {name: "note"},
		},
	},
	{table: "events", keys: []string{colSeq}, label: "events seq %s", cols: []textCol{
		{name: "at", quote: textrules.SlugMax, ident: canonTimeDefect},
		{name: "entity"},
		{name: "event"},
		{name: "detail"},
	}},
}

// R17 re-checks every STORED value against the write-time text rule it was
// written under (§7): §8.1's UTF-8 validity refusal and its control set, and
// §4's identifier grammar and bounds. It is the detection half of a class of
// rules §8.5's loader does not enforce — the loader validates statement shape
// and literal token form, not value domains — so no verb can produce a finding
// here.
//
// The rule FETCHES in SQL and JUDGES in Go, and that split is not a
// preference. On this project's driver SQLite's text functions (LENGTH, GLOB,
// LIKE, substr) read a stored TEXT value as NUL-terminated, so a value
// prefixed with 0x00 measures as empty to every one of them while the bytes
// are genuinely stored: a pure-SQL predicate would report neither its control
// bytes nor its length. The same choice closes the story-id tail, whose
// schema CHECK (`GLOB 'S[0-9]*'`) constrains nothing after the first digit.
//
// Its placement is R4's exactly: red, in full `verify` and in `--fast`, and
// NOT in DBOnly — `load` runs DBOnly alone (§8.5), whose door is bounded to
// grammar and execution posture by ratified decision.
func R17(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var out []Violation
	for _, sc := range textScans {
		vs, err := sc.run(ctx, db)
		if err != nil {
			return nil, err
		}
		out = append(out, vs...)
	}
	return out, nil
}

// run scans one table. Every operand of the statement is a source literal
// from textScans above — no stored value and no caller input reaches the SQL
// text, and the statement takes no arguments.
func (sc textScan) run(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	sel := make([]string, 0, len(sc.keys)+len(sc.cols))
	sel = append(sel, sc.keys...)
	for _, c := range sc.cols {
		sel = append(sel, c.name)
	}
	// Every operand is a package-level source literal; nothing binds a value.
	q := `SELECT ` + strings.Join(sel, ", ") + ` FROM ` + sc.table +
		` ORDER BY ` + strings.Join(sc.keys, ", ")
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("R17: %s: %w", sc.table, err)
	}
	defer func() { _ = rows.Close() }()
	var out []Violation
	for rows.Next() {
		vals := make([]any, len(sel))
		scan := make([]any, len(sel))
		for i := range vals {
			scan[i] = &vals[i]
		}
		if err := rows.Scan(scan...); err != nil {
			return nil, fmt.Errorf("R17: %s: %w", sc.table, err)
		}
		out = append(out, sc.judge(vals)...)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("R17: %s: %w", sc.table, err)
	}
	return out, nil
}

// judge turns one scanned row into its findings: §8.1's control set on every
// column, then §4's grammar and bound on the ones that carry either.
func (sc textScan) judge(vals []any) []Violation {
	keys := make([]any, len(sc.keys))
	for i := range sc.keys {
		keys[i] = textrules.Quote(asText(vals[i]), textrules.SlugMax)
	}
	where := fmt.Sprintf(sc.label, keys...)
	var out []Violation
	for i, c := range sc.cols {
		v := asText(vals[len(sc.keys)+i])
		// Validity first, for validateText's reason: an invalid sequence is
		// no codepoint, and the control-set loop reads one as U+FFFD — a
		// byte it was handed but cannot see. The offset is in bytes and the
		// finding quotes nothing, the value's own bytes being the defect.
		if at, bad := textrules.InvalidUTF8String(v); bad {
			out = append(out, Violation{Rule: ruleR17, Message: fmt.Sprintf(
				"%s: %s is not valid UTF-8 (first invalid byte at offset %d); %s",
				where, c.name, at, r17Repair)})
			continue
		}
		// The offending byte is named and its position given; the value
		// itself is NOT quoted here, because a control-bearing value cannot
		// be shown without either escaping it into noise or emitting it.
		if r, at, found := textrules.ControlRune(v); found {
			out = append(out, Violation{Rule: ruleR17, Message: fmt.Sprintf(
				"%s: %s holds a control character (0x%02x) at rune %d; %s",
				where, c.name, r, at, r17Repair)})
			continue
		}
		if c.ident == nil {
			continue
		}
		if defect, bad := c.ident(v); bad {
			out = append(out, Violation{Rule: ruleR17, Message: fmt.Sprintf(
				"%s: %s %q %s; %s",
				where, c.name, textrules.Quote(v, c.quote), defect, r17Repair)})
		}
	}
	return out
}

// slugDefect is §4's epic-slug rule, grammar before bound so a finding names
// the one the value actually broke.
func slugDefect(s string) (string, bool) {
	if !textrules.SlugShape(s) {
		return "is not §4's kebab grammar", true
	}
	if !textrules.InBounds(s, textrules.SlugMax) {
		return fmt.Sprintf("is %d runes, past §4's %d-rune bound", textrules.RuneLen(s), textrules.SlugMax), true
	}
	return "", false
}

// storyIDDefect is §4's story-id rule, judged in Go for the reason R17's doc
// comment states: the schema's GLOB admits `S1x` and says nothing at all
// about the ceiling.
func storyIDDefect(s string) (string, bool) {
	if _, ok := textrules.StoryNum(s); !ok {
		return "is not `S` followed by a decimal number inside §4's int64 ceiling", true
	}
	return "", false
}

// r17CanonTime is §5's stored timestamp form: the layout now() writes and the
// importer normalises to. It mirrors internal/verb/pipeline.go's now and
// internal/verb/import_dates.go's canonTime, which are the two writers; a
// fourth independent spelling would be a divergence waiting to happen.
const r17CanonTime = "2006-01-02T15:04:05Z"

// canonTimeDefect judges a stored timestamp against that one form. It parses
// AND reformats, rather than matching a regexp or trusting time.Parse alone:
// Go's seconds element accepts a fractional part the layout does not carry, so
// the round trip is what rejects a value time.Parse tolerates but no verb
// writes. Calendar and clock ranges come from the parse; the byte-level form
// comes from the reformat. The predicate is a SHAPE check, not a range check —
// R17 asks whether a verb could have written the value, never whether the
// value is plausible.
func canonTimeDefect(s string) (string, bool) {
	t, err := time.Parse(r17CanonTime, s)
	if err != nil || t.Format(r17CanonTime) != s {
		return "is not §5's stored timestamp form `" + r17CanonTime + "`", true
	}
	return "", false
}

// r17DayOnly is §5's stored DAY form: the layout `epic close` writes and, since
// the amendment close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store,
// the layout the importer canonicalizes a corpus close_sweep to. It mirrors
// internal/verb/import_dates.go's dateOnly and the literal inside `epic close`,
// which are the two writers; internal/rules must not import internal/verb, so
// the cost r17CanonTime's comment names is accepted here for the same reason.
const r17DayOnly = "2006-01-02"

// dayOnlyDefect judges a stored close_sweep against that one day form. It is
// canonTimeDefect's shape against a different layout — parse AND reformat, so a
// value time.Parse tolerates but no verb writes is rejected by the round trip —
// with one addition the timestamp column does not need: an EMPTY value returns
// early, and the exemption is the schema's rather than a tolerance. §5.3's
// cross-field CHECK ties a non-empty close_sweep to status = 'CLOSED', so the
// column is empty on every non-CLOSED epic and an unconditional check would red
// every BACKLOG epic in existence. Like every R17 clause it is a SHAPE check
// and not a range check: a shaped but absurd day is the import door's business.
func dayOnlyDefect(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	t, err := time.Parse(r17DayOnly, s)
	if err != nil || t.Format(r17DayOnly) != s {
		return "is not §5's stored day form `" + r17DayOnly + "`", true
	}
	return "", false
}

// bound builds the rune-count check for a column whose §4 rule is a size and
// nothing else.
func bound(what string, limit int) func(string) (string, bool) {
	return func(s string) (string, bool) {
		if textrules.InBounds(s, limit) {
			return "", false
		}
		return fmt.Sprintf("is %d runes, past §4's %d-rune bound on a %s",
			textrules.RuneLen(s), limit, what), true
	}
}

// asText renders one scanned column. TEXT arrives as a string (or bytes,
// depending on the driver's mood); the INTEGER keys that locate a row are
// rendered decimal, and a NULL column — `tasks.epic` and `tasks.story` are the
// text ones — is the empty string, which breaks no rule.
func asText(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return fmt.Sprint(t)
	}
}
