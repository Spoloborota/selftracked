package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

const (
	epicBacklog   = "BACKLOG"
	epicActive    = "ACTIVE"
	epicPaused    = "PAUSED"
	epicClosed    = "CLOSED"
	epicDissolved = "DISSOLVED"

	evEpic = "epic"
)

// epicStatusVocabulary is §5's closed epic-status set — the domain
// internal/schema/ddl.sql:43-44 states as `CHECK (status IN (...))`. It is
// spelled here as a slice rather than reusing the constants inline so a
// refusal can PRINT it, which is the reason `statusVocabulary`
// (internal/verb/tasks_list.go) gives for being one; `import`'s epic pre-check is
// today's consumer (task #28). TestEpicStatusVocabularyMatchesTheSchema ties
// it to the CHECK so the two languages cannot drift.
var epicStatusVocabulary = []string{
	epicBacklog, epicActive, epicPaused, epicClosed, epicDissolved,
}

// EpicVerbs returns the S6 `epic` catalog entry.
func EpicVerbs() []cli.Verb {
	var goal, why string
	var activeOnly bool
	return []cli.Verb{{Name: "epic", Subs: []cli.Sub{
		{
			Name: evCreate, Arity: 1, EpicSlug: true, Usage: "epic create SLUG --goal G [--json]", Help: helpEpicCreate,
			Flags: func(fs *flag.FlagSet) { fs.StringVar(&goal, "goal", "", "the epic's goal (required)") },
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return epicCreate(e, pos[0], goal)
			},
		},
		{
			Name: "activate", Arity: 1, EpicSlug: true, Usage: "epic activate SLUG [--json]", Help: helpEpicActivate,
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return epicTransition(e, pos[0], epicActive, "")
			},
		},
		{
			Name: "pause", Arity: 1, EpicSlug: true, Usage: "epic pause SLUG --why TEXT [--json]", Help: helpEpicPause,
			Flags: func(fs *flag.FlagSet) { fs.StringVar(&why, "why", "", "the pause reason (required)") },
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				if blankText(why) {
					return refuse("usage", "epic pause requires --why carrying text")
				}
				return epicTransition(e, pos[0], epicPaused, why)
			},
		},
		{
			Name: "dissolve", Arity: 1, EpicSlug: true, Usage: "epic dissolve SLUG --why TEXT [--json]",
			Flags: func(fs *flag.FlagSet) { fs.StringVar(&why, "why", "", "the dissolve reason (required)") },
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				if blankText(why) {
					return refuse("usage", "epic dissolve requires --why carrying text")
				}
				return epicDissolve(e, pos[0], why)
			},
			Help: helpEpicDissolve,
		},
		{
			Name: subShow, Arity: 1, EpicSlug: true, Usage: "epic show SLUG [--json]", Help: helpEpicShow,
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return epicShowFull(e, pos[0])
			},
		},
		{
			Name: "list", Arity: 0, Usage: "epic list [--active] [--json]", Help: helpEpicList,
			Flags: func(fs *flag.FlagSet) { fs.BoolVar(&activeOnly, "active", false, "only ACTIVE epics") },
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return epicList(e, activeOnly)
			},
		},
		{
			Name: "close", Arity: 1, EpicSlug: true, Usage: "epic close SLUG [--json]", Help: helpEpicClose,
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return epicClose(e, pos[0])
			},
		},
	}}}
}

// slugOK enforces §4's permanent-slug rule: the kebab grammar AND the
// 1–64-rune bound. Both halves live in internal/textrules, so §7's R17
// re-checks the predicate this door applied rather than a second copy of it.
func slugOK(slug string) bool {
	return textrules.SlugShape(slug) && textrules.InBounds(slug, textrules.SlugMax)
}

// refuseSlugBound is the §4 bound's own refusal, kept apart from the grammar's
// so a caller learns which of the two rules the value broke.
func refuseSlugBound(slug string) error {
	return refuse("usage", "%q is %d runes; §4 bounds an epic slug to %d",
		bounded(slug), textrules.RuneLen(slug), textrules.SlugMax)
}

func epicCreate(e *cli.Env, slug, goal string) error {
	if !textrules.SlugShape(slug) {
		// The refusal names BOTH accepted spellings (§6.2, amendment
		// `every-door-takes-the-form-the-tool-prints`): this is the one slug
		// door that shape-checks before it writes, so it is the only one whose
		// refusal can teach the closed list to a caller who guessed a third.
		// The token quoted is the caller's own — the dispatcher restores it —
		// so a stripped residue is never printed back as the thing that failed.
		return refuse("usage", "%q is not a kebab-case slug; an epic is named SLUG or epic:SLUG", bounded(slug))
	}
	if !textrules.InBounds(slug, textrules.SlugMax) {
		return refuseSlugBound(slug)
	}
	if blankText(goal) {
		return refuse("usage", "epic create requires --goal carrying text")
	}
	if err := validateText("--goal", goal); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		if _, err := tx.ExecContext(context.Background(),
			`INSERT INTO epics (slug, goal, created_at) VALUES (?, ?, ?)`,
			slug, goal, now()); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		return []Event{{Entity: epicPrefix + slug, Event: evEpic, Detail: "create: " + goal}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{
			jsonEpicKey: slug, jsonStatusKey: epicBacklog, jsonActionKey: evCreate,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s [BACKLOG]\n", slug)
	return nil
}

func epicTransition(e *cli.Env, slug, target, note string) error {
	if err := validateText("--why", note); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		res, err := tx.ExecContext(context.Background(),
			`UPDATE epics SET status = ?, status_note = ? WHERE slug = ?`,
			target, note, slug)
		if err != nil {
			return nil, err //nolint:wrapcheck // the matrix trigger speaks through the mapper
		}
		// Rows-affected is the existence test (task #94): an UPDATE that
		// matched nothing is not a transition, and returning the events row
		// anyway would write an `epic:<slug>` entity R8 cannot resolve.
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, refuse("not-found", "no epic %q", bounded(slug))
		}
		detail := strings.ToLower(target)
		if note != "" {
			detail += ": " + note
		}
		return []Event{{Entity: epicPrefix + slug, Event: evEpic, Detail: detail}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		// `status` is the key `epic show` already reports the same fact
		// under; the transition needs no `action` beside the state it
		// reached.
		return printJSON(e, map[string]string{jsonEpicKey: slug, jsonStatusKey: target})
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s -> %s\n", slug, target)
	return nil
}

// epicDissolve has close-grade preconditions (§6.2): no IN-PROGRESS
// story, no open task homed here; PLANNED/READY/BLOCKED stories are
// auto-DISSOLVED, each with its own worklog row, in the same transaction.
//
// On a TERMINAL epic it refuses `terminal` before any of that runs
// (§6.4, amendment `epic-dissolve-on-a-terminal-epic-is-stated`): §6.4
// lists `epic dissolve` among the writes a CLOSED or DISSOLVED epic
// refuses, `{"code":"terminal"}`, exit 1. Without the precheck the
// cascade went first and the epic UPDATE second, so from DISSOLVED the
// self-edge the §5.3 matrix permits carried the whole verb and COMMITTED
// — a rewritten `status_note`, a further worklog row per re-cascaded
// story, a further epic events row — while from CLOSED the matrix
// aborted only after the cascade had run. The guard stands at the top of
// the transaction rather than merely ahead of dissolveStories: the
// refusal is a property of the epic's own status, so it precedes the
// child-dependent blocker list too, and a terminal epic answers
// `terminal` whatever its children are. That ordering follows the two
// precedences already decided for this guard — `reopen`'s terminal-epic
// check precedes its terminal-status check, and `criteria met` meets the
// terminal guard before the runnable refusal.
//
// refuseTerminalEpic, not refuseTerminalEpicExcept: §6.4's carve-out on a
// verb-closed epic is `story dissolve` of ONE non-terminal story, which
// removes a close-condition violation. Dissolving the EPIC removes none —
// it rewrites the record whose gate the close passed — so the carve-out
// does not reach here, and a verb-closed epic refuses exactly as an
// imported-CLOSED or a DISSOLVED one does.
//
// One consequence beyond the amendment: the guard reads the epic's row, so
// a slug no epic carries refuses `not-found` where the verb used to report
// `-> DISSOLVED` at exit 0 over an UPDATE that matched nothing. That is the
// RowsAffected family task #94 covers; this site was closed here, ahead of
// the rest of the family, and the sweep closed the other four —
// `epic activate`, `epic pause`, `park`, `unpark` and `config set` each
// guard their own UPDATE now, so no verb in the family writes an events row
// over an UPDATE that matched no row.
//
// The gate stands at the door and not at each write, because `why` reaches
// three columns from here — the epic's status_note, the epic event's detail,
// and every auto-dissolved story's worklog note through dissolveStories — and
// this verb reached none of §8.1's write-time text rules at all: a lone
// invalid byte and a raw control byte alike landed in the dump (task #194).
func epicDissolve(e *cli.Env, slug, why string) error {
	if err := validateText("--why", why); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		if err := refuseTerminalEpic(ctx, tx, slug, "epic dissolve"); err != nil {
			return nil, err
		}
		if blockers, err := dissolveBlockers(ctx, tx, slug); err != nil {
			return nil, err
		} else if len(blockers) > 0 {
			return nil, refuse("blocked", "epic:%s cannot dissolve:\n  %s",
				bounded(slug), strings.Join(blockers, "\n  "))
		}
		if err := dissolveStories(ctx, tx, slug, why); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE epics SET status = 'DISSOLVED', status_note = ? WHERE slug = ?`,
			why, slug); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		return []Event{{Entity: epicPrefix + slug, Event: evEpic, Detail: "dissolve: " + why}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{jsonEpicKey: slug, jsonStatusKey: epicDissolved})
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s -> DISSOLVED\n", slug)
	return nil
}

func dissolveBlockers(ctx context.Context, tx *sql.Tx, slug string) ([]string, error) {
	var blockers []string
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM stories WHERE epic = ? AND status = 'IN-PROGRESS'`, slug)
	if err != nil {
		return nil, fmt.Errorf("dissolve: %w", err)
	}
	blockers, err = drainStrings(rows, blockers, "story %s is IN-PROGRESS")
	if err != nil {
		return nil, err
	}
	trows, err := tx.QueryContext(ctx, `
		SELECT '#' || id || CASE WHEN parked <> ''
			THEN ' is parked here — unpark it or edit --detach'
			ELSE ' is ' || status || ' and homed here' END
		FROM tasks WHERE epic = ? AND status IN ('OPEN','IN-REVIEW','NEEDS-TRIAGE')`, slug)
	if err != nil {
		return nil, fmt.Errorf("dissolve: %w", err)
	}
	return drainStrings(trows, blockers, "task %s")
}

func dissolveStories(ctx context.Context, tx *sql.Tx, slug, why string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM stories WHERE epic = ? AND status IN ('PLANNED','READY','BLOCKED') ORDER BY id`, slug)
	if err != nil {
		return fmt.Errorf("dissolve: %w", err)
	}
	ids, err := drainStrings(rows, nil, "%s")
	if err != nil {
		return err
	}
	for _, sid := range ids {
		if _, err := tx.ExecContext(ctx,
			`UPDATE stories SET status = 'DISSOLVED', blocked = '' WHERE epic = ? AND id = ?`,
			slug, sid); err != nil {
			return err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		if err := appendWorklog(ctx, tx, slug, sid, "DISSOLVED", "", "", "",
			"auto-dissolved with the epic: "+why); err != nil {
			return err
		}
	}
	return nil
}

func drainStrings(rows *sql.Rows, out []string, format string) ([]string, error) {
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		out = append(out, fmt.Sprintf(format, v))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}
	return out, nil
}

func epicShowFull(e *cli.Env, slug string) error {
	return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		sections := []epicSection{
			// A story's blocked reason and an episode's gate and review ride
			// their composed lines when non-empty, as show prints them (§6.2,
			// amendment `show-prints-the-gate-and-the-block`).
			{secStories, storiesSectionSQL},
			{secCriteria, criteriaSectionSQL},
			// The forward artifact lookup (amendment
			// `show-verbs-print-linked-artifacts`): R3's on-disk guarantee
			// needs a reader, or a linked ADR is invisible.
			{jsonArtifactsKey, epicLinkLines},
			{secWorklog, `SELECT seq || ' ' || story || ' ' || state || ' ' || commits || ' ' || note
			             || CASE WHEN gate <> '' THEN ' gate: ' || gate ELSE '' END
			             || CASE WHEN review <> '' THEN ' review: ' || review ELSE '' END
			             FROM worklog WHERE epic = ? ORDER BY seq`},
		}
		if e.JSON {
			return epicShowJSON(ctx, e, db, slug, sections)
		}
		return epicShowText(ctx, e, db, slug, sections)
	})
}

// epicSection is one `epic show` section: its header and its query.
type epicSection struct{ header, q string }

// epicShowJSON is one JSON document (§6.1: --json on every verb means
// machine-readable output, not a JSON line followed by plain text — found by
// the S10 dogfood as task #6).
func epicShowJSON(ctx context.Context, e *cli.Env, db *sql.DB, slug string, sections []epicSection) error {
	goal, status, createdAt, err := epicHeader(ctx, db, slug)
	if err != nil {
		return err
	}
	doc := map[string]any{
		jsonEpicKey: slug, jsonGoalKey: goal, jsonStatusKey: status,
		jsonCreatedAtKey: createdAt,
	}
	for _, sec := range sections {
		if sec.header == secCriteria || sec.header == secStories {
			continue // two columns; composed below
		}
		lines, err := sectionLines(ctx, db, sec.q, slug)
		if err != nil {
			return err
		}
		doc[sec.header] = lines
	}
	stories, err := storyRows(ctx, db, slug)
	if err != nil {
		return err
	}
	doc[secStories] = stories.lines()
	doc[jsonStoryArtifactsKey] = stories.artifactLines()
	crit, err := criterionRows(ctx, db, slug)
	if err != nil {
		return err
	}
	doc[secCriteria] = crit.composed(" commits: ")
	return printJSON(e, doc)
}

// epicShowText prints the header alone — this verb prints its own
// `artifacts` section below, so showEpic's forward listing (task #110) would
// double it — then every section in order.
func epicShowText(ctx context.Context, e *cli.Env, db *sql.DB, slug string, sections []epicSection) error {
	goal, status, createdAt, err := epicHeader(ctx, db, slug)
	if err != nil {
		return err
	}
	printEpicHeadline(e, slug, status, goal)
	printEpicCreatedAt(e, createdAt)
	for _, sec := range sections {
		if sec.header == secCriteria {
			if err := printCriteriaSection(ctx, e, db, slug); err != nil {
				return err
			}
			continue
		}
		if sec.header == secStories {
			if err := printStoriesSection(ctx, e, db, slug); err != nil {
				return err
			}
			continue
		}
		lines, err := sectionLines(ctx, db, sec.q, slug)
		if err != nil {
			return err
		}
		for _, l := range lines {
			_, _ = fmt.Fprintf(e.Stdout, "  %s: %s\n", sec.header, textrules.EscapeInvisible(l))
		}
	}
	return nil
}

// storiesSectionSQL selects a story's id beside its composed line. A
// story's blocked reason rides the line when non-empty, as show prints it
// (§6.2, amendment `show-prints-the-gate-and-the-block`).
const storiesSectionSQL = `SELECT id, id || ' [' || status || '] ' || title
	|| CASE WHEN blocked <> '' THEN ' blocked: ' || blocked ELSE '' END
	FROM stories WHERE epic = ? ORDER BY id`

// jsonStoryArtifactsKey is `epic show --json`'s array of the epic's story
// links, each `SID <line>` (amendment
// `a-story-link-is-read-where-its-siblings-are`): a story carries any number
// of links, each with free prose, so appending them to the story's composed
// line could not be read back, and interleaving them into `stories` would
// break one element per story. A story id carries no space, so each element
// splits at its first.
const jsonStoryArtifactsKey = "story_artifacts"

// storyLine is one story of `epic show`'s stories section: its composed
// line and the artifact lines of its links, class → scope → relpath.
type storyLine struct {
	id, line string
	arts     []string
}

type storyLines []storyLine

func (s storyLines) lines() []string {
	out := make([]string, 0, len(s))
	for _, r := range s {
		out = append(out, r.line)
	}
	return out
}

func (s storyLines) artifactLines() []string {
	out := []string{}
	for _, r := range s {
		for _, a := range r.arts {
			out = append(out, r.id+" "+a)
		}
	}
	return out
}

// storyRows reads the stories section and each story's links, in the
// stories' own order.
func storyRows(ctx context.Context, db *sql.DB, slug string) (storyLines, error) {
	rows, err := db.QueryContext(ctx, storiesSectionSQL, slug)
	if err != nil {
		return nil, fmt.Errorf("epic show: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out storyLines
	for rows.Next() {
		var r storyLine
		if err := rows.Scan(&r.id, &r.line); err != nil {
			return nil, fmt.Errorf("epic show: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("epic show: %w", err)
	}
	for i := range out {
		out[i].arts, err = artifactLines(ctx, db, ref.Ref{Kind: ref.Story, Epic: slug, Story: out[i].id})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// printStoriesSection prints each story's line and, immediately below it,
// one `  artifacts:` line per link — under the story the way the epic's own
// are printed (§6.2's `link` row). Each line is escaped on its own, never
// derived from the JSON composition.
func printStoriesSection(ctx context.Context, e *cli.Env, db *sql.DB, slug string) error {
	stories, err := storyRows(ctx, db, slug)
	if err != nil {
		return err
	}
	for _, r := range stories {
		_, _ = fmt.Fprintf(e.Stdout, "  %s: %s\n", secStories, textrules.EscapeInvisible(r.line))
		printArtifactLines(e, r.arts)
	}
	return nil
}

// secCriteria is `epic show`'s criteria section, the one section whose rows
// carry a conditional second field (amendment `criteria-carry-their-commits`).
const secCriteria = "criteria"

// criteriaSectionSQL composes a criterion line and selects the row's
// `commits` beside it; the generic section drain reads the first column only.
const criteriaSectionSQL = `SELECT seq || ' [' || CASE met WHEN 1 THEN 'met' ELSE 'open' END || '] ' || criterion,
	commits FROM epic_criteria WHERE epic = ? ORDER BY seq`

// criterionLine is one composed criterion line and its cited range.
type criterionLine struct{ line, commits string }

type criterionLines []criterionLine

// composed renders the section as `--json` carries it: the composed line,
// the range appended behind sep when one is cited — the section's
// composed-line convention (§6.2, amendment `show-prints-the-gate-and-the-block`).
func (c criterionLines) composed(sep string) []string {
	out := make([]string, 0, len(c))
	for _, r := range c {
		l := r.line
		if r.commits != "" {
			l += sep + r.commits
		}
		out = append(out, l)
	}
	return out
}

func criterionRows(ctx context.Context, db *sql.DB, slug string) (criterionLines, error) {
	rows, err := db.QueryContext(ctx, criteriaSectionSQL, slug)
	if err != nil {
		return nil, fmt.Errorf("epic show: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out criterionLines
	for rows.Next() {
		var r criterionLine
		if err := rows.Scan(&r.line, &r.commits); err != nil {
			return nil, fmt.Errorf("epic show: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("epic show: %w", err)
	}
	return out, nil
}

// printCriteriaSection prints each criterion line and, when the row cites a
// range, `  commits: <value>` under it — nothing when the column is empty
// (§6.2's `criteria` row).
func printCriteriaSection(ctx context.Context, e *cli.Env, db *sql.DB, slug string) error {
	crit, err := criterionRows(ctx, db, slug)
	if err != nil {
		return err
	}
	for _, r := range crit {
		_, _ = fmt.Fprintf(e.Stdout, "  %s: %s\n", secCriteria, textrules.EscapeInvisible(r.line))
		if r.commits != "" {
			_, _ = fmt.Fprintf(e.Stdout, "  commits: %s\n", textrules.EscapeInvisible(r.commits))
		}
	}
	return nil
}

// sectionLines drains one epic-show section; an empty section marshals
// as [] in JSON, never null.
func sectionLines(ctx context.Context, db *sql.DB, q, slug string) ([]string, error) {
	rows, err := db.QueryContext(ctx, q, slug)
	if err != nil {
		return nil, fmt.Errorf("epic show: %w", err)
	}
	lines, err := drainStrings(rows, nil, "%s")
	if err != nil {
		return nil, err
	}
	if lines == nil {
		lines = []string{}
	}
	return lines, nil
}

func epicList(e *cli.Env, activeOnly bool) error {
	return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
		// The three columns are selected apart and the line composed in Go:
		// the JSON arm needs the fields, and one query producing both arms
		// is what keeps the text line and the document reporting the same
		// row (task #108).
		q := `SELECT slug, status, goal FROM epics`
		if activeOnly {
			q += ` WHERE status = 'ACTIVE'`
		}
		q += ` ORDER BY slug`
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			return fmt.Errorf("epic list: %w", err)
		}
		defer func() { _ = rows.Close() }()
		out := []epicListRow{}
		for rows.Next() {
			var r epicListRow
			if err := rows.Scan(&r.Epic, &r.Status, &r.Goal); err != nil {
				return fmt.Errorf("epic list: %w", err)
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("epic list: %w", err)
		}
		if e.JSON {
			return printJSON(e, out)
		}
		for _, r := range out {
			printEpicHeadline(e, r.Epic, r.Status, r.Goal)
		}
		return nil
	})
}

// closableStatus: close works from ACTIVE or PAUSED; BACKLOG never ran
// and dissolves instead (§6.2).
func closableStatus(ctx context.Context, tx *sql.Tx, slug string) error {
	var status string
	err := tx.QueryRowContext(ctx, `SELECT status FROM epics WHERE slug = ?`, slug).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no epic %q", bounded(slug))
	}
	if err != nil {
		return fmt.Errorf("close: %w", err)
	}
	if status == epicBacklog {
		return refuse("blocked", "epic:%s is BACKLOG — it never ran; dissolve it instead", bounded(slug))
	}
	if status != epicActive && status != epicPaused {
		return refuse("blocked", "epic:%s is %s; close works from ACTIVE or PAUSED", bounded(slug), status)
	}
	return nil
}

// epicClose is the atomic retro (§6.4): the complete blocker list, then
// one transaction — criteria check, status sweep, dated stamp, events
// row — with active_verb written and deleted INSIDE it, so a crash rolls
// the flag away with everything else.
func epicClose(e *cli.Env, slug string) error {
	var checkOutput []string
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		if err := closableStatus(ctx, tx, slug); err != nil {
			return nil, err
		}
		blockers, output, err := closeBlockers(ctx, tx, slug, recordApprovals)
		if err != nil {
			return nil, err
		}
		checkOutput = output
		if len(blockers) > 0 {
			// The COMPLETE blocker list, not the first hit (§6.4).
			return nil, refuse("blocked", "epic:%s cannot close:\n  %s",
				bounded(slug), strings.Join(blockers, "\n  "))
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO meta (key, value) VALUES ('active_verb', 'epic-close')`); err != nil {
			return nil, fmt.Errorf("close: %w", err)
		}
		today := time.Now().UTC().Format("2006-01-02")
		if _, err := tx.ExecContext(ctx,
			`UPDATE epics SET status = 'CLOSED', close_sweep = ? WHERE slug = ?`,
			today, slug); err != nil {
			return nil, err //nolint:wrapcheck // the close-gate trigger speaks through the mapper
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM meta WHERE key = 'active_verb'`); err != nil {
			return nil, fmt.Errorf("close: %w", err)
		}
		return []Event{{Entity: epicPrefix + slug, Event: evEpic, Detail: "close: " + today}}, nil
	})
	if err != nil {
		return err
	}
	return reportEpicClose(e, slug, checkOutput)
}

// reportEpicClose writes the close's own account: the criteria lines
// condition (3) produced, then the transition. Under --json the lines ride
// INSIDE the one document — printing them beside it would be the two-format
// answer §6.1 refuses (task #108).
func reportEpicClose(e *cli.Env, slug string, checkOutput []string) error {
	if e.JSON {
		if checkOutput == nil {
			checkOutput = []string{} // an epic with no runnable criterion marshals [], never null
		}

		return printJSON(e, map[string]any{
			jsonEpicKey: slug, jsonStatusKey: epicClosed, "check": checkOutput,
		})
	}
	for _, l := range checkOutput {
		_, _ = fmt.Fprintln(e.Stdout, textrules.EscapeInvisible(l))
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s -> CLOSED\n", slug)

	return nil
}

// epicListRow is one epic as `epic list` reports it. The text arm renders
// these same three fields through printEpicHeadline, so the line and the
// document cannot disagree about what the row says.
type epicListRow struct {
	Epic   string `json:"epic"`
	Status string `json:"status"`
	Goal   string `json:"goal"`
}
