package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// relTripleArity: <id> <type> <id>.
const relTripleArity = 3

const (
	relDepends    = "depends"
	relRelates    = "relates"
	relSupersedes = "supersedes"
	relDuplicates = "duplicates"

	evRel = "rel"
)

// RelationVerbs returns the S5b `rel` catalog entry plus `log`.
func RelationVerbs() []cli.Verb {
	return []cli.Verb{relVerb(), logVerb()}
}

func relVerb() cli.Verb {
	var note string
	return cli.Verb{Name: "rel", Subs: []cli.Sub{
		{
			Name: subAdd, Arity: relTripleArity,
			Usage: "rel add <id> <depends|relates|supersedes> <id> [--note N] [--json]",
			Flags: func(fs *flag.FlagSet) { fs.StringVar(&note, "note", "", "why the relation exists") },
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return relAdd(e, pos, note)
			},
			Help: helpRelAdd,
		},
		{
			Name: "rm", Arity: relTripleArity,
			Usage: "rel rm <id> <type> <id> [--json]",
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return relRM(e, pos)
			},
			Help: helpRelRm,
		},
		{
			Name: "tree", Arity: 1,
			Usage: "rel tree <id> [--json]",
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return relTree(e, pos)
			},
			Help: helpRelTree,
		},
		{
			Name: "cycles", Arity: 0,
			Usage: "rel cycles [--json]",
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return relCycles(e)
			},
			Help: helpRelCycles,
		},
	}}
}

func relType(tok string, forAdd bool) (string, error) {
	switch tok {
	case relDepends, relRelates, relSupersedes:
		return tok, nil
	case relDuplicates:
		// The duplicates fact has one writer (set-status --dup-of) and one
		// remover (reopen); rel never offers it (§5.6).
		if forAdd {
			return "", refuse("usage", "rel has no duplicates type; set-status --dup-of is its single writer")
		}
		return "", refuse("usage", "rel has no duplicates type; reopen is its single remover")
	}
	return "", refuse("usage", "unknown relation type %q", bounded(tok))
}

func relAdd(e *cli.Env, pos []string, note string) error {
	from, err := taskID(pos[0])
	if err != nil {
		return err
	}
	typ, err := relType(pos[1], true)
	if err != nil {
		return err
	}
	to, err := taskID(pos[2])
	if err != nil {
		return err
	}
	if err := validateText("--note", note); err != nil {
		return err
	}
	// In the verb body, before the transaction opens — where every other
	// pre-write refusal on this verb sits (§6.1's write-verb order).
	if err := refuseBlankGiven("rel add", flagNoteArg, note); err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		return relAddTx(tx, from, typ, to, note)
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{
			jsonRefKey: ref.TaskRef(from), "type": typ, "to": ref.TaskRef(to), jsonActionKey: subAdd,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s %s %s\n", ref.TaskRef(from), typ, ref.TaskRef(to))
	return nil
}

func relAddTx(tx *sql.Tx, from int64, typ string, to int64, note string) ([]Event, error) {
	ctx := context.Background()
	if err := relAddChecks(ctx, tx, from, typ, to); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO task_links (from_task, to_task, type, note) VALUES (?, ?, ?, ?)`,
		from, to, typ, note); err != nil {
		return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
	}
	detail := "add " + typ + " " + ref.TaskRef(to)
	// Trimmed, unlike `createDetail`'s deliberate bare `== ""` (amendment
	// `a-given-flag-carries-text`): that branch trims nothing because the
	// stored column and the detail must read one value the same way, and
	// there a blank note could still be stored. Here `relAdd`'s screen above
	// makes a blank note unreachable through the verb, so the two readings
	// cannot diverge — and a `": "` introducing invisible bytes is a
	// separator promising a reason that never arrives.
	if !blankText(note) {
		detail += ": " + note
	}
	return []Event{{Entity: ref.TaskRef(from), Event: evRel, Detail: detail}}, nil
}

// relAddChecks validates both endpoints, the §5.6 target-status rule, the
// cycle rule for directed types, and — LAST, where the INSERT's own PRIMARY
// KEY used to raise it — the edge that already exists, so no §6.1 code moves.
func relAddChecks(ctx context.Context, tx *sql.Tx, from int64, typ string, to int64) error {
	target, err := scanTask(ctx, tx, to)
	if err != nil {
		return err
	}
	if _, err := scanTask(ctx, tx, from); err != nil {
		return err
	}
	// depends/supersedes refuse LABEL and DUPLICATE targets: a LABEL can
	// never become terminal, a DUPLICATE masks its canonical (§5.6).
	if typ != relRelates && (target.Status == statusLabel || target.Status == statusDuplicate) {
		return refuse("bad-target", "%s is %s; %s targets must be workable tasks",
			ref.TaskRef(to), target.Status, typ)
	}
	if typ != relRelates {
		cyclic, err := wouldCycle(ctx, tx, typ, from, to)
		if err != nil {
			return err
		}
		if cyclic {
			return refuse("cycle", "adding %s %s→%s would create a cycle",
				typ, ref.TaskRef(from), ref.TaskRef(to))
		}
	}

	return refuseExistingEdge(ctx, tx, from, typ, to)
}

// refuseExistingEdge refuses re-adding an edge the pair already carries,
// naming both endpoints and the type (§6.1 composed constraint refusal, task
// #113's convention at the site the ruling names). `task_links`'s composite
// PRIMARY KEY aborts as `UNIQUE constraint failed: task_links.from_task,
// task_links.to_task, task_links.type` — a message that names the columns
// rather than the tasks, and reads as an internal error rather than as the
// no-op it is.
//
// The remedy is `rel rm`, not a re-run: `rel add` INSERTs, so a repeat with a
// different `--note` does not rewrite the note either. Race-free inside the
// write transaction (the pipeline holds the instance EXCLUSIVE, §6.1), with
// the PRIMARY KEY as the backstop.
func refuseExistingEdge(ctx context.Context, tx *sql.Tx, from int64, typ string, to int64) error {
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM task_links WHERE from_task = ? AND to_task = ? AND type = ?`,
		from, to, typ).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("resolve edge: %w", err)
	}
	return refuseConstraint("%s already %s %s; rel rm removes that edge, rel add does not rewrite it",
		ref.TaskRef(from), typ, ref.TaskRef(to))
}

// wouldCycle walks same-type edges from `to` looking for `from` — the
// edge about to be added would close a loop exactly when to reaches from.
func wouldCycle(ctx context.Context, tx *sql.Tx, typ string, from, to int64) (bool, error) {
	seen := map[int64]bool{}
	frontier := []int64{to}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if cur == from {
			return true, nil
		}
		if seen[cur] {
			continue
		}
		seen[cur] = true
		next, err := outEdges(ctx, tx, cur, typ)
		if err != nil {
			return false, err
		}
		frontier = append(frontier, next...)
	}
	return false, nil
}

// outEdges lists cur's same-type successors.
func outEdges(ctx context.Context, tx *sql.Tx, cur int64, typ string) ([]int64, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT to_task FROM task_links WHERE from_task = ? AND type = ?`, cur, typ)
	if err != nil {
		return nil, fmt.Errorf("cycle walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []int64
	for rows.Next() {
		var next int64
		if err := rows.Scan(&next); err != nil {
			return nil, fmt.Errorf("cycle walk: %w", err)
		}
		out = append(out, next)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cycle walk: %w", err)
	}
	return out, nil
}

func relRM(e *cli.Env, pos []string) error {
	from, err := taskID(pos[0])
	if err != nil {
		return err
	}
	typ, err := relType(pos[1], false)
	if err != nil {
		return err
	}
	to, err := taskID(pos[2])
	if err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		res, err := tx.ExecContext(ctx,
			`DELETE FROM task_links WHERE from_task = ? AND to_task = ? AND type = ?`, from, to, typ)
		if err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, refuse("not-found", "no %s link %s→%s", typ, ref.TaskRef(from), ref.TaskRef(to))
		}
		return []Event{{
			Entity: ref.TaskRef(from), Event: evRel,
			Detail: "rm " + typ + " " + ref.TaskRef(to),
		}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{
			jsonRefKey: ref.TaskRef(from), "type": typ, "to": ref.TaskRef(to), jsonActionKey: "rm",
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "removed %s %s %s\n", ref.TaskRef(from), typ, ref.TaskRef(to))
	return nil
}

func relTree(e *cli.Env, pos []string) error {
	id, err := taskID(pos[0])
	if err != nil {
		return err
	}
	return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		// Syntax first, existence second: taskID has already refused a
		// non-task token usage, and an id no task carries is refused
		// not-found here — before the link query, whose emptiness is
		// reserved for a task that exists and has no edges.
		if err := refuseUnknownRef(ctx, db, ref.Ref{Kind: ref.Task, Task: id}); err != nil {
			return err
		}
		// relates is stored once and read undirected from both ends —
		// SAME rendering whichever side asks (§5.6); directed types list
		// their inbound edges labeled as such.
		rows, err := db.QueryContext(ctx, `
			SELECT type, '#' || to_task, note FROM task_links WHERE from_task = ?
			UNION ALL
			SELECT type, '#' || from_task, note FROM task_links
			WHERE to_task = ? AND type = 'relates'
			UNION ALL
			SELECT type || ' (inbound)', '#' || from_task, note FROM task_links
			WHERE to_task = ? AND type <> 'relates'
			ORDER BY 1, 2`, id, id, id)
		if err != nil {
			return fmt.Errorf("rel tree: %w", err)
		}
		defer func() { _ = rows.Close() }()
		// The edges are collected before anything is printed so the --json
		// arm can answer with ONE document (§6.1): a row-at-a-time writer
		// cannot, and this listing is bounded by one task's degree.
		edges := []relEdge{}
		for rows.Next() {
			var edge relEdge
			if err := rows.Scan(&edge.Type, &edge.Other, &edge.Note); err != nil {
				return fmt.Errorf("rel tree: %w", err)
			}
			edges = append(edges, edge)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("rel tree: %w", err)
		}
		if e.JSON {
			return printJSON(e, map[string]any{jsonRefKey: ref.TaskRef(id), "edges": edges})
		}
		for _, edge := range edges {
			_, _ = fmt.Fprintf(e.Stdout, "%s %s %s %s\n", ref.TaskRef(id), edge.Type, edge.Other,
				textrules.EscapeInvisible(edge.Note))
		}
		return nil
	})
}

// relEdge is one line of `rel tree`. `type` carries the ` (inbound)`
// qualifier the query composes, exactly as the text line does — the
// direction is part of the type as this verb reports it, not a second field
// the text arm lacks.
type relEdge struct {
	Type  string `json:"type"`
	Other string `json:"other"`
	Note  string `json:"note,omitempty"`
}

func relCycles(e *cli.Env) error {
	return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		// Advisory scan: any task that can reach itself over depends or
		// supersedes edges. rel add refuses new cycles, so hits here mean
		// raw-SQL writes — worth reporting, not guessing about.
		cycles := []relCycle{}
		for _, typ := range []string{relDepends, relSupersedes} {
			hits, err := cycleStarts(ctx, db, typ)
			if err != nil {
				return err
			}
			for _, id := range hits {
				cycles = append(cycles, relCycle{Ref: ref.TaskRef(id), Type: typ})
			}
		}
		if e.JSON {
			// The clean answer is an EMPTY array, not the "no cycles" line:
			// a caller filtering on length needs no second spelling of zero.
			return printJSON(e, map[string]any{"cycles": cycles})
		}
		for _, c := range cycles {
			_, _ = fmt.Fprintf(e.Stdout, "cycle: %s (%s)\n", c.Ref, c.Type)
		}
		if len(cycles) == 0 {
			_, _ = fmt.Fprintln(e.Stdout, "no cycles")
		}
		return nil
	})
}

// logVerb lists the events trail for one entity (§6.2).
func logVerb() cli.Verb {
	var limit int
	return cli.Verb{Name: "log", Subs: []cli.Sub{{
		Arity: 1,
		Usage: "log <ref> [--limit N] [--json]",
		Flags: func(fs *flag.FlagSet) { fs.IntVar(&limit, "limit", 0, "show only the last N events") },
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			r, err := ref.Parse(pos[0])
			if err != nil {
				return refuseBadRef(err)
			}
			entity := canonicalEntity(r)
			return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
				// Syntax first, existence second: ref.Parse has already
				// refused a malformed token usage above, and a reference
				// naming no entity is refused not-found here — before the
				// events query, whose empty trail is reserved for an entity
				// that exists and has no events.
				if err := refuseUnknownRef(ctx, db, r); err != nil {
					return err
				}
				q := `SELECT seq, at, event, detail FROM events WHERE entity = ? ORDER BY seq`
				args := []any{entity}
				if limit > 0 {
					q = `SELECT seq, at, event, detail FROM (
						SELECT seq, at, event, detail FROM events WHERE entity = ?
						ORDER BY seq DESC LIMIT ?) ORDER BY seq`
					args = append(args, limit)
				}
				rows, err := db.QueryContext(ctx, q, args...)
				if err != nil {
					return fmt.Errorf("log: %w", err)
				}
				defer func() { _ = rows.Close() }()
				// Drained before printing so --json answers with one
				// document; `--limit` is the caller's bound on the size.
				events := []logEvent{}
				for rows.Next() {
					var ev logEvent
					if err := rows.Scan(&ev.Seq, &ev.At, &ev.Event, &ev.Detail); err != nil {
						return fmt.Errorf("log: %w", err)
					}
					events = append(events, ev)
				}
				if err := rows.Err(); err != nil {
					return fmt.Errorf("log: %w", err)
				}
				e.Rows = len(events)
				if e.JSON {
					// The identifier is the ENTITY the trail is keyed by —
					// the token `events.entity` stores — because `log` reads
					// all four ref kinds and `ref` names only a task.
					return printJSON(e, map[string]any{"entity": entity, "events": events})
				}
				for _, ev := range events {
					_, _ = fmt.Fprintf(e.Stdout, "%d %s %s %s\n", ev.Seq, textrules.EscapeInvisible(ev.At), ev.Event,
						textrules.EscapeInvisible(ev.Detail))
				}
				return nil
			})
		},
		Help: helpLog,
	}}}
}

// relCycle is one advisory hit of `rel cycles`: the task that reaches
// itself, and over which edge type.
type relCycle struct {
	Ref  string `json:"ref"`
	Type string `json:"type"`
}

// logEvent is one events row as `log` reports it. `detail` keeps its
// `omitempty` for the rows that carry none (`unpark` writes an empty one).
type logEvent struct {
	Seq    int64  `json:"seq"`
	At     string `json:"at"`
	Event  string `json:"event"`
	Detail string `json:"detail,omitempty"`
}

// cycleStarts lists tasks that can reach themselves over typ edges.
func cycleStarts(ctx context.Context, db *sql.DB, typ string) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `
		WITH RECURSIVE walk(start, cur) AS (
			SELECT from_task, to_task FROM task_links WHERE type = ?1
			UNION
			SELECT walk.start, l.to_task FROM walk
			JOIN task_links l ON l.from_task = walk.cur AND l.type = ?1
		)
		SELECT DISTINCT start FROM walk WHERE start = cur ORDER BY start`, typ)
	if err != nil {
		return nil, fmt.Errorf("rel cycles: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("rel cycles: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rel cycles: %w", err)
	}
	return out, nil
}

// canonicalEntity renders a parsed ref the one way events store entities.
func canonicalEntity(r ref.Ref) string {
	switch r.Kind {
	case ref.Task:
		return ref.TaskRef(r.Task)
	case ref.Epic:
		return epicPrefix + r.Epic
	case ref.Story:
		return epicPrefix + r.Epic + "/" + r.Story
	case ref.Artifact:
		return pos0(r)
	}
	return ""
}
