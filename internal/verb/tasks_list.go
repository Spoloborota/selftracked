package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// ---- list / ready ----

func listVerb() cli.Verb {
	var status, epic, story string
	var parked, labels bool
	return cli.Verb{Name: "list", Subs: []cli.Sub{{
		Arity: 0, EpicFlags: []string{flagEpic},
		Usage: "list [--status S] [--epic SLUG] [--story SID] [--parked] [--labels] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&status, "status", "", "show only tasks in this status; an unknown status is refused")
			fs.StringVar(&epic, "epic", "", "show only tasks homed to this epic; an unknown epic is refused")
			fs.StringVar(&story, "story", "", "show only tasks attributed to this story of --epic; an unknown story is refused")
			fs.BoolVar(&parked, "parked", false, "only parked tasks")
			fs.BoolVar(&labels, "labels", false, "include LABEL marker rows")
		},
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			if err := checkStatusFilter(status); err != nil {
				return err
			}
			if err := checkLabelFilter(status, labels); err != nil {
				return err
			}
			if err := checkParkedFilter(status, parked); err != nil {
				return err
			}
			// --story takes create's screens: S<number>, and an epic beside
			// it (amendment list-filters-by-story).
			if err := screenStoryFlag(story, epic != ""); err != nil {
				return err
			}
			return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
				if err := checkEpicFilter(ctx, db, epic); err != nil {
					return err
				}
				if story != "" {
					if err := refuseMissingStory(ctx, db, epic, story); err != nil {
						return err
					}
				}
				q, args := listTasksSQL(status, epic, story, parked, labels)
				return listQuery(ctx, e, db, q, args...)
			})
		},
		Help: helpList,
	}}}
}

// listTasksSQL builds `list`'s query from its filters, each an equality
// test ANDed onto the rest.
func listTasksSQL(status, epic, story string, parked, labels bool) (string, []any) {
	// v_backlog already hides LABEL (§5); --labels widens to the raw table
	// instead.
	var q strings.Builder
	q.WriteString(`SELECT id, title, status, status_note, parked, COALESCE(epic,''), '', COALESCE(story,'')
		FROM tasks WHERE 1=1`)
	if !labels {
		q.WriteString(` AND status <> 'LABEL'`)
	}
	var args []any
	for _, f := range []struct{ col, val string }{{"status", status}, {"epic", epic}, {"story", story}} {
		if f.val != "" {
			q.WriteString(` AND ` + f.col + ` = ?`)
			args = append(args, f.val)
		}
	}
	if parked {
		q.WriteString(` AND parked <> ''`)
	}
	q.WriteString(` ORDER BY id`)
	return q.String(), args
}

// statusVocabulary is §5's closed task-status set, the domain `--status`
// filters over. It is spelled here as a slice rather than reusing the
// constants inline so the refusal can PRINT it.
var statusVocabulary = []string{
	statusOpen, statusInReview, statusTriage, statusDone, statusWontDo, statusDuplicate, statusLabel,
}

// listStatusWay is the sentence the status refusal adds after the
// vocabulary (amendment `the-tool-meets-the-agents-guesses`): the values
// agents pass here are a story's statuses, a parking state and the words of
// other trackers, and each has its own way in this tool.
const listStatusWay = "Stories carry their own statuses and are shown by `strk epic show SLUG`; " +
	"parking is the --parked flag; `strk ready` lists the tasks that can start"

// checkStatusFilter refuses a `--status` value outside that vocabulary
// (task #98). The filter is an equality test against a closed column, so a
// value no task can carry matches nothing BY CONSTRUCTION — and `list` used
// to answer that with an empty listing at exit 0, which reads exactly like
// "no task is in this status". The commonest way to reach it is the comma
// list the flag does not take (`--status OPEN,DONE`), and a typo is the
// next; neither is a state of the backlog, and neither should look like one.
//
// The empty string is the absent-flag sentinel (§6.1 flag presence) and is
// admitted unchanged: it means "no filter", not "the empty status".
func checkStatusFilter(status string) error {
	if status == "" || slices.Contains(statusVocabulary, status) {
		return nil
	}

	return refuse("usage", "%q is not a task status; --status takes one of: %s. %s",
		bounded(status), strings.Join(statusVocabulary, ", "), listStatusWay)
}

// checkLabelFilter refuses `--status LABEL` without `--labels` (task #31).
// list hides the LABEL marker rows by default, so the two clauses it
// builds — `status <> 'LABEL'` and `status = ?` — are unsatisfiable
// together: the filter matches nothing BY CONSTRUCTION, and an empty
// listing at exit 0 reads as "no task is in this status" for the one
// status the vocabulary refusal itself advertises as legal.
//
// It runs AFTER checkStatusFilter and before the Read that opens the
// database: vocabulary first, combination second, so `--status LABELS
// --labels` takes the vocabulary refusal, and a `--status LABEL` given
// beside an unknown `--epic` never reaches checkEpicFilter's lookup.
func checkLabelFilter(status string, labels bool) error {
	if status != statusLabel || labels {
		return nil
	}

	return refuse("usage", "--status LABEL requires --labels; the LABEL marker rows are hidden from list without it")
}

// parkableStatuses is the domain §5's `tasks` CHECK states for a non-empty
// `parked` — `CHECK (parked = <the empty string> OR status IN
// ('OPEN','NEEDS-TRIAGE'))`, internal/schema/ddl.sql:89. The guard and its
// message both read THIS slice, so the refusal cannot drift from the
// constraint it reports.
var parkableStatuses = []string{statusOpen, statusTriage}

// checkParkedFilter refuses `--parked` beside a `--status` no parked task
// can carry (task #188). The CHECK permits a non-empty `parked` only on
// OPEN and NEEDS-TRIAGE, so the `--status` equality test and the non-empty
// `parked` test are unsatisfiable together for every other status: the
// filter matches nothing BY CONSTRUCTION, and an empty listing at exit 0
// reads exactly like "no task of this status is parked" — which for OPEN
// and NEEDS-TRIAGE is a real and changeable state of the backlog and for
// the other five can never be one.
//
// The empty string is §6.1's absent-flag sentinel and is admitted
// unchanged: bare `--parked` means "no status filter", not "the empty
// status", and it is a legal, common invocation.
//
// It runs AFTER checkLabelFilter and before the Read that opens the
// database: vocabulary first, LABEL second, parked third, so `--status
// LABEL --labels --parked` reaches this refusal while `--status LABEL
// --parked` keeps the LABEL one, and an unknown `--epic` given beside a
// refused pair is never looked up.
func checkParkedFilter(status string, parked bool) error {
	if !parked || status == "" || slices.Contains(parkableStatuses, status) {
		return nil
	}

	return refuse("usage",
		"--status %s cannot be combined with --parked; a task carries a parked reason only while it is %s",
		status, strings.Join(parkableStatuses, " or "))
}

// checkEpicFilter refuses an `--epic` value that names no epic, at `list` and
// at `ready` alike (task #22, amendment
// `every-door-takes-the-form-the-tool-prints`). It is checkStatusFilter's
// argument on the sibling flag: the filter is an equality test, so a slug no
// epic carries matches nothing BY CONSTRUCTION, and an empty listing at exit 0
// is indistinguishable from "this epic has no tasks" — a real and common
// state. The vocabulary is the difference, and the reason this costs a query
// where the status filter costs none: an epic's domain lives in the database,
// not in a compile-time slice.
//
// One rule, existence: a malformed slug names no epic either, and takes the
// same refusal rather than a second class. The empty string is §6.1's
// absent-flag sentinel and is admitted unchanged — it means "no filter", and
// the one value that could have reached here empty by other means, the bare
// token `epic:`, is refused at the dispatcher's strip before this runs.
func checkEpicFilter(ctx context.Context, db *sql.DB, slug string) error {
	if slug == "" {
		return nil
	}
	var one int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM epics WHERE slug = ?`, slug).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no epic %q", bounded(slug))
	}
	if err != nil {
		return fmt.Errorf("epic filter: %w", err)
	}

	return nil
}

func readyVerb() cli.Verb {
	var epic string
	return cli.Verb{Name: subReady, Subs: []cli.Sub{{
		Arity: 0, EpicFlags: []string{flagEpic},
		Usage: "ready [--epic SLUG] [--json]",
		Flags: func(fs *flag.FlagSet) { fs.StringVar(&epic, "epic", "", "filter by epic") },
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
				if err := checkEpicFilter(ctx, db, epic); err != nil {
					return err
				}
				// The epic's status rides each row whose epic is not ACTIVE
				// (amendment ready-names-an-epic-that-is-not-active, #389):
				// v_ready keeps its definition, and the row says what the
				// count alone hides.
				q := `SELECT r.id, r.title, r.status, r.status_note, r.parked, COALESCE(r.epic,''),
					CASE WHEN e.status IS NULL OR e.status = 'ACTIVE' THEN '' ELSE e.status END, ''
					FROM v_ready r LEFT JOIN epics e ON e.slug = r.epic`
				var args []any
				if epic != "" {
					q += ` WHERE r.epic = ?`
					args = append(args, epic)
				}
				return listQuery(ctx, e, db, q, args...)
			})
		},
		Help: helpReady,
	}}}
}

func listQuery(ctx context.Context, e *cli.Env, db *sql.DB, q string, args ...any) error {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []taskRow
	for rows.Next() {
		var t taskRow
		if err := rows.Scan(&t.ID, &t.Title, &t.Status, &t.Note, &t.Parked, &t.Epic, &t.EpicStatus, &t.story); err != nil {
			return fmt.Errorf("list: %w", err)
		}
		t.renderID = ref.TaskRef(t.ID)
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list: %w", err)
	}
	e.Rows = len(out)
	if e.JSON {
		type item struct {
			Ref    string `json:"ref"`
			Title  string `json:"title"`
			Status string `json:"status"`
			Parked string `json:"parked,omitempty"`
			Epic   string `json:"epic,omitempty"`
			// Story is set by `list` alone, on an attributed task
			// (amendment list-filters-by-story); `ready` passes none.
			Story string `json:"story,omitempty"`
			// EpicStatus is set by `ready` alone, on a row whose epic is
			// not ACTIVE (#389).
			EpicStatus string `json:"epic_status,omitempty"`
		}
		items := make([]item, 0, len(out))
		for _, t := range out {
			items = append(items, item{
				Ref: t.renderID, Title: t.Title, Status: t.Status, Parked: t.Parked, Epic: t.Epic,
				Story: t.story, EpicStatus: t.EpicStatus,
			})
		}
		return printJSON(e, items)
	}
	for _, t := range out {
		line := fmt.Sprintf("%s %s [%s]", t.renderID, textrules.EscapeInvisible(t.Title), t.Status)
		if t.EpicStatus != "" {
			line += " — epic " + textrules.EscapeInvisible(t.Epic) + " is " + t.EpicStatus
		}
		_, _ = fmt.Fprintln(e.Stdout, line)
	}
	return nil
}
