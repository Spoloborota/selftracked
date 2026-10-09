// Package rules holds the §7 integrity rules that need only the database —
// no filesystem, no git, no serialization. Born at S4 because §8.5 makes
// `load` run exactly this subset (R6–R9, R12) before its atomic rename;
// S7 wraps the `verify` verb and its reporting contract around the same
// code. Nothing here prints, exits, or knows about verbs: it returns
// violations and lets the caller decide what they cost.
package rules

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// Violation is one broken rule instance.
type Violation struct {
	Rule    string // "R6" … "R12"
	Message string
}

// DBOnly runs the pure-SQL Stage-1 subset `load` depends on: R6, R7, R8,
// R9, R12. This set is §8.5's contract (a boundary forgery or trail-less
// terminal state never survives to the rename), fixed when S4 closed —
// R4 is deliberately NOT here. `verify` and `--fast` need R4 too, so they
// call R4 alongside DBOnly (see verify); `load` keeps calling DBOnly alone.
func DBOnly(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var all []Violation
	for _, run := range []func(context.Context, schema.Queryer) ([]Violation, error){
		r6, r7, r8, r9, r12,
	} {
		v, err := run(ctx, db)
		if err != nil {
			return nil, err
		}
		all = append(all, v...)
	}
	return all, nil
}

// R4 is the worklog structural rule (§7): every worklog.story is a real
// story of its epic or a `V-<n>` row (V only on a CLOSED epic), and every
// correction row targets an existing SMALLER seq of the SAME story that is
// itself a non-correction row (the no-chains backstop, R7's shape) whose
// state it mirrors. Pure-SQL, so it joins the `--fast` set — a malformed
// correction is caught at the commit boundary — but it is not in DBOnly:
// see the note there.
func R4(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var out []Violation
	// 1a: a non-V story that does not exist among the epic's stories.
	rows, err := db.QueryContext(ctx, `
		SELECT w.epic, w.seq FROM worklog w
		WHERE w.story NOT GLOB 'V-[0-9]*'
		  AND NOT EXISTS (SELECT 1 FROM stories s WHERE s.epic = w.epic AND s.id = w.story)`)
	if err != nil {
		return nil, fmt.Errorf("R4: %w", err)
	}
	out, err = collect(rows, out, "R4", "worklog %v/%v names a story that does not exist")
	if err != nil {
		return nil, err
	}
	// 1b: a V-row on an epic that is not CLOSED.
	rows, err = db.QueryContext(ctx, `
		SELECT w.epic, w.seq FROM worklog w
		WHERE w.story GLOB 'V-[0-9]*'
		  AND NOT EXISTS (SELECT 1 FROM epics e WHERE e.slug = w.epic AND e.status = 'CLOSED')`)
	if err != nil {
		return nil, fmt.Errorf("R4: %w", err)
	}
	out, err = collect(rows, out, "R4", "worklog %v/%v is a V-row on a non-CLOSED epic")
	if err != nil {
		return nil, err
	}
	// 2–4: a correction whose target is missing, not smaller, a different
	// story, itself a correction, or a different state.
	rows, err = db.QueryContext(ctx, `
		SELECT w.epic, w.seq FROM worklog w
		WHERE w.corrects IS NOT NULL AND NOT EXISTS (
			SELECT 1 FROM worklog t
			WHERE t.epic = w.epic AND t.seq = w.corrects AND t.seq < w.seq
			  AND t.story = w.story AND t.corrects IS NULL AND t.state = w.state)`)
	if err != nil {
		return nil, fmt.Errorf("R4: %w", err)
	}
	return collect(rows, out, "R4",
		"worklog %v/%v corrects a row that is missing, larger, a different story/state, or itself a correction")
}

// r6: DONE story ⇔ DONE worklog row with non-empty commits, both
// directions, correction rows excluded from the count (§7).
func r6(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var out []Violation
	rows, err := db.QueryContext(ctx, `
		SELECT s.epic, s.id FROM stories s
		WHERE s.status = 'DONE' AND NOT EXISTS (
			SELECT 1 FROM worklog w
			WHERE w.epic = s.epic AND w.story = s.id AND w.state = 'DONE'
			  AND w.commits <> '' AND w.corrects IS NULL)`)
	if err != nil {
		return nil, fmt.Errorf("R6: %w", err)
	}
	out, err = collect(rows, out, "R6", "DONE story %s/%s has no DONE worklog row with commits")
	if err != nil {
		return nil, err
	}
	rows, err = db.QueryContext(ctx, `
		SELECT w.epic, w.story FROM worklog w
		WHERE w.state = 'DONE' AND w.corrects IS NULL AND w.commits <> ''
		  AND w.story GLOB 'S[0-9]*'
		  AND NOT EXISTS (
			SELECT 1 FROM stories s
			WHERE s.epic = w.epic AND s.id = w.story AND s.status = 'DONE')`)
	if err != nil {
		return nil, fmt.Errorf("R6: %w", err)
	}
	return collect(rows, out, "R6", "DONE worklog row %s/%s has no DONE story")
}

// r7: duplicates links ⇔ dup_of, one-to-one; no dup_of target is itself
// DUPLICATE (no chains or cycles).
func r7(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var out []Violation
	rows, err := db.QueryContext(ctx, `
		SELECT t.id, t.dup_of FROM tasks t
		WHERE t.dup_of IS NOT NULL AND NOT EXISTS (
			SELECT 1 FROM task_links l
			WHERE l.from_task = t.id AND l.to_task = t.dup_of AND l.type = 'duplicates')`)
	if err != nil {
		return nil, fmt.Errorf("R7: %w", err)
	}
	out, err = collect(rows, out, "R7", "task #%v has dup_of=%v but no duplicates link")
	if err != nil {
		return nil, err
	}
	rows, err = db.QueryContext(ctx, `
		SELECT l.from_task, l.to_task FROM task_links l
		WHERE l.type = 'duplicates' AND NOT EXISTS (
			SELECT 1 FROM tasks t WHERE t.id = l.from_task AND t.dup_of = l.to_task)`)
	if err != nil {
		return nil, fmt.Errorf("R7: %w", err)
	}
	out, err = collect(rows, out, "R7", "duplicates link #%v→#%v has no matching dup_of")
	if err != nil {
		return nil, err
	}
	rows, err = db.QueryContext(ctx, `
		SELECT t.id, t.dup_of FROM tasks t JOIN tasks c ON c.id = t.dup_of
		WHERE c.status = 'DUPLICATE'`)
	if err != nil {
		return nil, fmt.Errorf("R7: %w", err)
	}
	return collect(rows, out, "R7", "task #%v points dup_of at #%v, itself DUPLICATE (chain)")
}

// The R8 fingerprint exemption's two literals (§7; amendment
// import-tasks-refuse-a-repeat-corpus): the event name `import` rows carry,
// and the prefix a corpus fingerprint opens with.
const (
	evImport           = "import"
	corpusEntityPrefix = "corpus:"
	corpusHexDigits    = 64
)

// isCorpusFingerprint reports whether entity is EXACTLY `corpus:` followed by
// 64 lowercase hex digits — the grammar §6.2's guard writes and §7's R8 exempts
// from the existence half. Narrow on purpose: a token that merely starts with
// the prefix names no fingerprint and stays R8's business.
func isCorpusFingerprint(entity string) bool {
	hexDigits, ok := strings.CutPrefix(entity, corpusEntityPrefix)
	if !ok || len(hexDigits) != corpusHexDigits {
		return false
	}
	for _, c := range hexDigits {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// r8: every events.entity resolves — §4 grammar plus existence.
func r8(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	// paths/config/gate-skip events are instance-scoped: their entity
	// carries the affected token verbatim (or, for gate-skip, a fixed
	// instance token), not a §4 reference (spec §5.9, R8 carve-out;
	// amendments instance-scoped-events-and-r8, gate-skip-joins-the-r8-carve-out,
	// and — scoped by event type AND token — import-tasks-refuse-a-repeat-corpus).
	rows, err := db.QueryContext(ctx,
		`SELECT seq, entity, event FROM events
		 WHERE event NOT IN ('paths', 'config', 'gate-skip') ORDER BY seq`)
	if err != nil {
		return nil, fmt.Errorf("R8: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Violation
	for rows.Next() {
		var seq int64
		var entity, event string
		if err := rows.Scan(&seq, &entity, &event); err != nil {
			return nil, fmt.Errorf("R8: %w", err)
		}
		vs, err := r8Judge(ctx, db, seq, entity, event)
		if err != nil {
			return nil, err
		}
		out = append(out, vs...)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("R8: %w", err)
	}
	return out, nil
}

// r8Judge is R8's verdict on ONE events row: the violations it earns, empty
// when its entity resolves or is exempt. It is a function of its own because
// the row's judgment now carries two exemptions and two lookups, and the loop
// above owes the reader nothing but the iteration.
func r8Judge(ctx context.Context, db schema.Queryer, seq int64, entity, event string) ([]Violation, error) {
	// The corpus fingerprint an `import` row records names no entity: it
	// is the SHA-256 of a corpus's bytes, §6.2's re-import guard key. The
	// exemption is a SHAPE CHECK and not a skip — an `import` row whose
	// entity merely starts `corpus:` is judged as any other reference —
	// and it is qualified by the event name so the importer's own `#NN`
	// and `epic:SLUG` rows, and a genuine artifact of class `corpus`,
	// all stay in scope.
	if event == evImport && isCorpusFingerprint(entity) {
		return nil, nil
	}
	r, err := ref.Parse(entity)
	if err != nil {
		resolved, perr := importNamesAPathToken(ctx, db, event, entity)
		if perr != nil {
			return nil, perr
		}
		if resolved {
			return nil, nil
		}
		return []Violation{{
			Rule:    "R8",
			Message: fmt.Sprintf("events seq %d: entity %q does not parse", seq, entity),
		}}, nil
	}
	exists, err := refExists(ctx, db, r)
	if err != nil {
		return nil, err
	}
	if !exists {
		return []Violation{{
			Rule:    "R8",
			Message: fmt.Sprintf("events seq %d: entity %q does not exist", seq, entity),
		}}, nil
	}
	return nil, nil
}

// importNamesAPathToken is R8's second, narrower exemption (§7; amendment
// `import-events-cover-stories-and-paths`, task #238): the path-dictionary
// token an `import` row carries since the importer began writing one events
// row per imported path-dictionary row. `dictToken` renders `CLASS` or
// `CLASS@SCOPE` — no colon — so it is not a §4 reference and never parses,
// while the carve-out in r8's own query skips that token only under the
// `paths`, `config` and `gate-skip` event names, which an `import` row does
// not share.
//
// Unlike the corpus fingerprint's exemption, this one is NOT a shape check and
// not a skip: it performs the real existence check R8 promises everywhere
// else, because the token names a real row rather than a guard key. An entity
// that resolves to neither a §4 reference nor a live dictionary row falls
// through to the caller's "does not parse" violation, so a genuinely
// malformed `import` entity is still caught.
func importNamesAPathToken(ctx context.Context, db schema.Queryer, event, entity string) (bool, error) {
	if event != evImport {
		return false, nil
	}
	return pathTokenExists(ctx, db, entity)
}

// pathTokenSplit is one candidate reading of a `dictToken`: the (class, scope)
// pair the token could have been composed from.
type pathTokenSplit struct{ class, scope string }

// pathTokenSplits enumerates every reading of entity as a `dictToken`, in the
// order `dictToken` itself would have produced them: first the scope-less form
// (the whole string is the class), then each `@` in turn as the class/scope
// boundary, left to right. The token's separator is AMBIGUOUS because the
// importer applies no shape rule to either half — `insertPaths` bounds the
// root and nothing else — so a class may itself contain `@` and a single
// leftmost cut would misread it.
func pathTokenSplits(entity string) []pathTokenSplit {
	out := []pathTokenSplit{{class: entity}}
	for i := range len(entity) {
		if entity[i] == '@' {
			out = append(out, pathTokenSplit{class: entity[:i], scope: entity[i+1:]})
		}
	}
	return out
}

// pathTokenExists reports whether entity is a live `path_dictionary` row's own
// `dictToken`. Every candidate split is tried and the token resolves if ANY of
// them names a row: the separator is not fixed at a position, so a class
// containing `@` (which the import door permits) must not be misread into a
// class/scope pair that exists nowhere and flip an honest row red. One query
// per candidate; a token carries a handful of `@` at most.
//
// An accepted residue, stated rather than hidden: a class that is a bare
// positive integer is ambiguous with the §4 task form and resolves as a task
// reference before this fallback is ever reached.
func pathTokenExists(ctx context.Context, db schema.Queryer, entity string) (bool, error) {
	for _, c := range pathTokenSplits(entity) {
		var one int
		err := db.QueryRowContext(ctx,
			`SELECT 1 FROM path_dictionary WHERE class = ? AND scope = ?`, c.class, c.scope).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return false, fmt.Errorf("R8 path token: %w", err)
		}
		return true, nil
	}
	return false, nil
}

func refExists(ctx context.Context, db schema.Queryer, r ref.Ref) (bool, error) {
	var q string
	var args []any
	switch r.Kind {
	case ref.Task:
		q, args = `SELECT 1 FROM tasks WHERE id = ?`, []any{r.Task}
	case ref.Epic:
		q, args = `SELECT 1 FROM epics WHERE slug = ?`, []any{r.Epic}
	case ref.Story:
		q, args = `SELECT 1 FROM stories WHERE epic = ? AND id = ?`, []any{r.Epic, r.Story}
	case ref.Artifact:
		q, args = `SELECT 1 FROM artifacts WHERE class = ? AND scope = ? AND relpath = ?`,
			[]any{r.Class, r.Scope, r.Rel}
	default:
		return false, nil
	}
	var one int
	err := db.QueryRowContext(ctx, q, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("R8 existence: %w", err)
	}
	return true, nil
}

// r9: sqlite_sequence ≥ MAX(id) per AUTOINCREMENT table (only when the
// table has rows; an absent sequence row counts as 0), and the archive
// boundary is present, a non-negative integer, and exactly 0 in schema v1
// and v2 — no verb can write it, so any other value is the raw-SQL tamper
// signature (§8.2).
func r9(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var out []Violation
	for _, tbl := range []struct{ name, id string }{
		{"tasks", "id"}, {"artifacts", "id"}, {"events", "seq"},
	} {
		var maxID, seq int64
		var hasRows bool
		// The names come from the fixed list above, never from input.
		q := fmt.Sprintf(`SELECT COALESCE(MAX(%s),0), COUNT(*) > 0 FROM %s`, tbl.id, tbl.name)
		if err := db.QueryRowContext(ctx, q).Scan(&maxID, &hasRows); err != nil {
			return nil, fmt.Errorf("R9: %w", err)
		}
		if !hasRows {
			continue
		}
		err := db.QueryRowContext(ctx,
			`SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = ?), 0)`, tbl.name).Scan(&seq)
		if err != nil {
			return nil, fmt.Errorf("R9: %w", err)
		}
		if seq < maxID {
			out = append(out, Violation{
				Rule:    "R9",
				Message: fmt.Sprintf("%s: sqlite_sequence %d below MAX(%s) %d", tbl.name, seq, tbl.id, maxID),
			})
		}
	}
	boundary, err := boundaryViolation(ctx, db)
	if err != nil {
		return nil, err
	}
	return append(out, boundary...), nil
}

// boundaryViolation is R9's second clause: in every schema version so far the archive
// boundary must be present and the exact byte-string "0". §8.2's tamper
// argument is TEXTUAL — the only value any verb writes is the canonical
// "0" seed, so ANY other spelling is the raw-SQL signature. A numeric test
// would let "+0", "-0", "00" pass (all parse to 0) even though no verb
// could have written them (found by the S7 close review); the string test
// catches the tamper act itself, not merely a non-zero value.
func boundaryViolation(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var raw sql.NullString
	err := db.QueryRowContext(ctx,
		`SELECT value FROM meta WHERE key = 'events_archived_through'`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) || !raw.Valid {
		return []Violation{{Rule: "R9", Message: "meta.events_archived_through is missing"}}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("R9: %w", err)
	}
	if raw.String != "0" {
		return []Violation{{
			Rule: "R9",
			Message: "meta.events_archived_through = " + raw.String +
				`; must be exactly "0" in every schema version so far — any other value is the raw-SQL tamper signature`,
		}}, nil
	}
	return nil, nil
}

// r12: every terminal epic, task and DISSOLVED story has a matching trail
// — a terminal state with no trail is the forgery signature.
//
// What makes a row MATCHING is defined by §7 R12 (amendment
// `r12-names-what-a-matching-event-is`): a row of the entity's transition
// event whose detail records the transition into the entity's CURRENT
// terminal status. Mere existence of a row under the entity's event name
// does not match, because for an epic `create`, `close` and `dissolve` all
// ride the one event name `epic` — so an epic forged CLOSED by raw SQL,
// holding nothing but its `epic create` row, is red here. The two stamps
// are read through the fragments in epics.go, which hold them once.
//
// An `import` row matches on entity and event alone, its detail never read:
// §10's importer obligation writes one row per imported task and one per epic
// that is terminal, received worklog rows, or received terminal story rows,
// and — since amendment `import-events-cover-stories-and-paths` — one per
// story and one per path-dictionary row; the epic row's detail carries the
// date-source map, not a transition.
//
// The detail correlation is SCOPED TO EPICS and the task half is the
// EXISTENCE TEST — the ratified contract, not a lag (amendment
// `r12-scopes-detail-correlation-to-epics`). A task's transition event is
// `set-status`, whose detail §5.9 fixes as the `--note` text VERBATIM, so no
// task events row records the status it moved into and there is nothing to
// correlate against; the literal reading is unimplementable rather than
// merely unlanded, and no rewrite can retrofit an append-only history. The
// residue is accepted and stated: a forged terminal task whose only trail is
// a bare `set-status` row — a row the forger also wrote — passes here.
//
// The story half names its discriminator (amendment
// `r12-story-half-names-its-discriminator`). The DONE half stays R6's, which
// already cross-checks it bidirectionally against a DONE worklog row with
// commits, so this function must not touch DONE stories or the two rules
// would double-report one defect. A DISSOLVED story matches through either
// its OWN terminal worklog row — `story dissolve` appends one, and `epic
// dissolve`'s cascade appends one per auto-dissolved story — or the epic's
// `import` row, the same entity-and-event match the epic half uses. The
// symmetry is what makes it safe both ways: a lawful legacy corpus carries
// the epic's import row by §10's obligation (whose "or received terminal
// story rows" clause exists for exactly the stories-only corpus), while a
// raw-SQL writer who flips a story to DISSOLVED writes neither row.
func r12(ctx context.Context, db schema.Queryer) ([]Violation, error) {
	var out []Violation
	rows, err := db.QueryContext(ctx, `
		SELECT t.id FROM tasks t
		WHERE t.status IN ('DONE','WONT-DO','DUPLICATE') AND NOT EXISTS (
			SELECT 1 FROM events e
			WHERE e.entity = '#' || t.id AND e.event IN ('set-status','import'))`)
	if err != nil {
		return nil, fmt.Errorf("R12: %w", err)
	}
	out, err = collect(rows, out, "R12", "terminal task #%v has no events trail")
	if err != nil {
		return nil, err
	}
	// The stamp clauses are correlated with e.status, so a CLOSED epic
	// carrying only a dissolve stamp (and the reverse) is red too: the row
	// must record the transition into the status the epic is IN.
	//
	// Both concatenated operands are the epics.go fragments applied to a
	// SOURCE LITERAL — no value, no input, nothing derived from either
	// reaches the SQL text, and the query takes no arguments. gosec cannot
	// see that across the call, so the exemption is stated here rather than
	// by inlining a second copy of the stamps, which is the drift those
	// fragments exist to prevent (the same exemption R16 carries).
	// The operands are package-level SQL fragments over source literals.
	rows, err = db.QueryContext(ctx, `
		SELECT e.slug, e.status FROM epics e
		WHERE e.status IN ('CLOSED','DISSOLVED')
		  AND NOT EXISTS (
			SELECT 1 FROM events ev
			WHERE ev.entity = 'epic:' || e.slug AND ev.event = 'import')
		  AND NOT (e.status = 'CLOSED'    AND `+ClosedByVerbSQL(`e.slug`)+`)
		  AND NOT (e.status = 'DISSOLVED' AND `+dissolvedByVerbSQL(`e.slug`)+`)`)
	if err != nil {
		return nil, fmt.Errorf("R12: %w", err)
	}
	out, err = collect(rows, out, "R12",
		"terminal epic %v has no events row recording the transition into %v")
	if err != nil {
		return nil, err
	}
	// The story half: DISSOLVED only, and the two discriminators the doc
	// comment names. The import row is matched on entity and event alone —
	// its detail carries the date-source map, never a transition.
	rows, err = db.QueryContext(ctx, `
		SELECT s.epic, s.id FROM stories s
		WHERE s.status = 'DISSOLVED'
		  AND NOT EXISTS (
			SELECT 1 FROM worklog w
			WHERE w.epic = s.epic AND w.story = s.id AND w.state = 'DISSOLVED')
		  AND NOT EXISTS (
			SELECT 1 FROM events ev
			WHERE ev.entity = 'epic:' || s.epic AND ev.event = 'import')`)
	if err != nil {
		return nil, fmt.Errorf("R12: %w", err)
	}
	return collect(rows, out, "R12", "DISSOLVED story %v/%v has no dissolution trail")
}

// collect drains a 1- or 2-column violation query into messages.
func collect(rows *sql.Rows, out []Violation, rule, format string) ([]Violation, error) {
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rule, err)
	}
	for rows.Next() {
		vals := make([]any, len(cols))
		scan := make([]any, len(cols))
		for i := range vals {
			scan[i] = &vals[i]
		}
		if err := rows.Scan(scan...); err != nil {
			return nil, fmt.Errorf("%s: %w", rule, err)
		}
		out = append(out, Violation{Rule: rule, Message: fmt.Sprintf(format, vals...)})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", rule, err)
	}
	return out, nil
}
