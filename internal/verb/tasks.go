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

// Verbs returns the S5a task-lifecycle catalog entries.
// The status vocabulary, spelled once.
const (
	statusOpen      = "OPEN"
	statusInReview  = "IN-REVIEW"
	statusTriage    = "NEEDS-TRIAGE"
	statusDone      = "DONE"
	statusWontDo    = "WONT-DO"
	statusDuplicate = "DUPLICATE"
	statusLabel     = "LABEL"

	jsonRefKey       = "ref"
	jsonEpicKey      = "epic"
	jsonGoalKey      = "goal"
	jsonStatusKey    = "status"
	jsonTitleKey     = "title"
	jsonStoryKey     = "story"
	jsonArtifactsKey = "artifacts"
	jsonArtifactKey  = "artifact"
	jsonParkedKey    = "parked"
	jsonTargetKey    = "target"
	// jsonCreatedAtKey is the epic column R10(b) measures its idle window
	// from, surfaced by the two epic show arms as one text line and one
	// JSON key under the column's own spelling (amendment
	// the-idle-anchor-has-a-reader). The label and the key are the same
	// string, as storyFields already spells dod/consumes/produces.
	jsonCreatedAtKey = "created_at"
	// jsonActionKey names what a verb DID, for the subs whose text success
	// is a bare confirmation line and whose document would otherwise be an
	// identifier with no verb attached (§6.1's success-shape sentence, task
	// #108).
	jsonActionKey = "action"

	// setStatusArity: <id> <STATUS>.
	setStatusArity = 2
	epicPrefix     = "epic:"
	evUnpark       = "unpark"
	evCreate       = "create"
	evEdit         = "edit"
	// evReopen is both the verb's name and the events row it writes; the
	// two are the same word by design (§6.2 "logs `reopen`").
	evReopen = "reopen"

	// autoUnparkDetail is the §5.5 auto-unpark's events detail, spelled
	// once so `set-status` and `reopen` — the two status transitions that
	// clear `parked` — cannot drift apart (task #104).
	autoUnparkDetail = "auto-cleared by status transition"

	// Subverb names, verb names and flag spellings repeated across the
	// catalog, each spelled once.
	subAdd    = "add"
	subReady  = "ready"
	subShow   = "show"
	subSet    = "set"
	evPark    = "park"
	nameState = "state"
	// nameEdit is the `edit` verb's registration name — deliberately NOT
	// evEdit: that constant names the events family `edit --goal` writes on
	// an `epic:` entity, while this spells the verb's own catalog name
	// (same distinction as criteria.go's subEdit, task #256 B7).
	nameEdit    = "edit"
	flagNote    = "note"
	flagNoteArg = "--note"
	// flagAppendNote / flagAppendNoteArg are `--note`'s sibling on the task
	// branch (amendment `edit-gains-append-note`, task #272): `--note`
	// replaces the stored note in full, this one appends to it.
	flagAppendNote    = "append-note"
	flagAppendNoteArg = "--append-note"
	flagEpicArg       = "--epic"
	// flagEpic is that same flag under the spelling the FlagSet and the
	// registry's strip marker use — the name, without the dashes.
	flagEpic = "epic"
	// The remaining `edit` field flags, spelled once: each is named both by
	// the text screen and by a branch's cross-domain refusal.
	flagTitleArg    = "--title"
	flagGoalArg     = "--goal"
	flagDodArg      = "--dod"
	flagConsumesArg = "--consumes"
	flagProducesArg = "--produces"
	flagDetachArg   = "--detach"
	// The two worklog-cell flags `story done` and `worklog add` share, each
	// named by both verbs' text screens and by the given-but-blank screen
	// the amendment `a-given-flag-carries-text` added beside them.
	flagGateArg   = "--gate"
	flagReviewArg = "--review"
)

// Verbs returns the full verb catalog as the stages have built it:
// task lifecycle (S5a), relations/dictionary (S5b), epic/story/worklog/
// criteria (S6).
func Verbs() []cli.Verb {
	groups := [][]cli.Verb{
		{
			createVerb(), showVerb(), listVerb(), readyVerb(),
			setStatusVerb(), reopenVerb(), parkVerb(), unparkVerb(), editVerb(),
		},
		RelationVerbs(), ArtifactVerbs(), DictVerbs(),
		{StaleVerb(), GateVerb(), StateVerb(), PrimeVerb(), TelemetryVerb()},
		EpicVerbs(), StoryVerbs(), CriteriaVerbs(), ImportVerbs(),
	}
	var n int
	for _, g := range groups {
		n += len(g)
	}
	out := make([]cli.Verb, 0, n)
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func refuse(code, format string, args ...any) error {
	return &cli.CodedError{Code: code, Message: fmt.Sprintf(format, args...), Status: refusal}
}

// refuseHint is refuse carrying §6.1's hint: the one `strk` command a caller
// runs next. The bound is enforced where the error object is written.
func refuseHint(code, hint, format string, args ...any) error {
	return &cli.CodedError{Code: code, Message: fmt.Sprintf(format, args...), Status: refusal, Hint: hint}
}

// hintRefs is the hint every §6.2 reference door's grammar refusal carries:
// the glossary that spells each reference form.
const hintRefs = "strk help refs"

// refuseBadRef is the refusal a reference door (`show`, `edit`, `log`) gives
// a token ref.Parse refused: the parser's own text, pointing at the glossary.
func refuseBadRef(err error) error {
	return refuseHint("usage", hintRefs, "%v", err)
}

// refuseConstraint is the §6.1 constraint-class refusal a door composes for
// itself: the entities and the conflict in the message, `constraint` as the
// code, exit 1 (amendment `constraint-refusals-compose-their-messages`). The
// schema constraint it anticipates stays in place as the backstop — a
// precheck binds this door, the constraint binds every writer — so a caller
// that reaches the abort another way still gets the driver's account.
func refuseConstraint(format string, args ...any) error {
	return refuse(codeConstraint, format, args...)
}

// printJSON is this package's spelling of the one §6.1 success encoder,
// which lives in internal/cli so `dump`, `load` and `init` share it (task
// #108). The local name stays because every call site in this package reads
// as `printJSON(e, …)` and renaming forty of them would bury the sweep.
func printJSON(e *cli.Env, v any) error {
	return cli.EmitJSON(e, v) //nolint:wrapcheck // the encoder's own error prose is the contract
}

// taskRow is a task as verbs read and print it. `dupOf` is unexported like
// `renderID`: it is scanned and rendered inside this package and never
// marshalled through these tags — `show` builds its document literally and
// `list` has its own item struct (amendment
// `show-surfaces-what-the-row-stores`).
type taskRow struct {
	ID       int64  `json:"ref"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Note     string `json:"note,omitempty"`
	Parked   string `json:"parked,omitempty"`
	Epic     string `json:"epic,omitempty"`
	dupOf    sql.NullInt64
	renderID string
}

func scanTask(ctx context.Context, q interface {
	QueryRowContext(qctx context.Context, query string, args ...any) *sql.Row
}, id int64,
) (taskRow, error) {
	var t taskRow
	var epic sql.NullString
	err := q.QueryRowContext(ctx,
		`SELECT id, title, status, status_note, parked, COALESCE(epic, ''), dup_of FROM tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.Title, &t.Status, &t.Note, &t.Parked, &epic.String, &t.dupOf)
	if errors.Is(err, sql.ErrNoRows) {
		return t, refuse("not-found", "no task %s", ref.TaskRef(id))
	}
	if err != nil {
		return t, fmt.Errorf("read task: %w", err)
	}
	t.Epic = epic.String
	t.renderID = ref.TaskRef(t.ID)
	return t, nil
}

// ---- create ----

func createVerb() cli.Verb {
	var title, status, note, epic string
	var label bool
	return cli.Verb{Name: "create", Subs: []cli.Sub{{
		Arity: 0, EpicFlags: []string{flagEpic},
		// The alternation names its default (§6.2's `create` row, amendment
		// `contract-answers-the-first-hour`): three statuses listed bare read
		// as if the first were the default, and it is not — bare `create`
		// lands NEEDS-TRIAGE.
		Usage: "create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default NEEDS-TRIAGE)]" +
			" [--note N] [--epic SLUG] [--label] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&title, "title", "", "the task title (required, must carry text)")
			fs.StringVar(&status, "status", "", "initial status: OPEN, IN-REVIEW or NEEDS-TRIAGE; absent lands NEEDS-TRIAGE")
			fs.StringVar(&note, flagNote, "", "the status note; it also reaches the event trail verbatim")
			fs.StringVar(&epic, "epic", "", "home epic slug")
			fs.BoolVar(&label, "label", false, "create a LABEL marker row")
		},
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			target, err := createTarget(title, note, epic, status, label)
			if err != nil {
				return err
			}
			var id int64
			err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
				stamp := now()
				var epicVal any
				if epic != "" {
					if err := refuseTerminalEpic(context.Background(), tx, epic, "create --epic"); err != nil {
						return nil, err
					}
					epicVal = epic
				}
				err := tx.QueryRowContext(context.Background(),
					`INSERT INTO tasks (title, status, status_note, epic, created_at, updated_at)
					 VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
					title, target, note, epicVal, stamp, stamp).Scan(&id)
				if err != nil {
					return nil, fmt.Errorf("create: %w", err)
				}
				return []Event{{Entity: ref.TaskRef(id), Event: evCreate, Detail: createDetail(title, note)}}, nil
			})
			if err != nil {
				return err
			}
			if e.JSON {
				return printJSON(e, map[string]string{jsonRefKey: ref.TaskRef(id)})
			}
			_, _ = fmt.Fprintln(e.Stdout, ref.TaskRef(id))
			return nil
		},
		Help: helpCreate,
	}}}
}

// createDetail composes the `create` event's payload: the title, and the
// `--note` verbatim behind a marker when one was given (amendment
// `create-notes-reach-the-trail`).
//
// §5.9 fixes `detail` as "the verb's human-readable payload, VERBATIM" and
// makes the trail — not the single overwritten `status_note` column — the
// place a superseded note survives. A create-time note was the one entry
// path where that failed (task #115): the detail carried the title alone,
// so the first later `set-status` without `--note` bound an empty string
// into the unconditional UPDATE and emitted an empty detail, and the note
// existed on no surface at all — not the column, not the dump, not the
// trail. Writing it here rather than reading the old value at `set-status`
// keeps §5.9's own rule intact: a `set-status` row's detail is the `--note`
// text, and a transition that logged some earlier verb's note would be a
// second contract on that field.
//
// The note rides UNBOUNDED, as `set-status` and `epic pause` already write
// theirs: §5.9 bounds `edit`'s operands because that verb re-writes fields
// of unbounded prose repeatedly, while a create happens once per task and
// its note is the same kind of payload a transition note is.
func createDetail(title, note string) string {
	// Bare `== ""`, deliberately (task #163): this branch RENDERS, it does
	// not gate. It decides whether the detail carries a note segment, and
	// `--note` is optional and non-destructive at creation — nothing it can
	// overwrite exists yet. Trimming here would put the stored column and
	// the events detail on two different readings of the same value.
	if note == "" {
		return title
	}
	return title + "; note: " + note
}

// createTarget validates create's flags and resolves the initial status.
// Terminal statuses at creation exist only via import (§6.2): the flag's
// domain is the three non-terminal states, and LABEL has its own flag.
func createTarget(title, note, epic, status string, label bool) (string, error) {
	for _, f := range [][2]string{{flagTitleArg, title}, {flagNoteArg, note}, {flagEpicArg, epic}} {
		if err := validateText(f[0], f[1]); err != nil {
			return "", err
		}
	}
	if blankText(title) {
		return "", refuse("usage", "create requires --title carrying text")
	}
	// `--title` keeps its own message: it is REQUIRED, so "requires --title
	// carrying text" is the true sentence there. `--note` is optional, so
	// its refusal names omission as the repair instead.
	if err := refuseBlankGiven("create", flagNoteArg, note); err != nil {
		return "", err
	}
	switch {
	case label && status != "":
		return "", refuse("usage", "--label and --status are mutually exclusive")
	case label:
		return statusLabel, nil
	case status == "":
		return statusTriage, nil
	}
	switch status {
	case statusOpen, statusInReview, statusTriage:
		return status, nil
	}
	return "", refuse("status", "create cannot produce status %q; terminal statuses exist only via import",
		bounded(status))
}

// ---- show ----

func showVerb() cli.Verb {
	return cli.Verb{Name: subShow, Subs: []cli.Sub{{
		Arity: 1,
		Usage: "show <ref> [--json]",
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			r, err := ref.Parse(pos[0])
			if err != nil {
				return refuseBadRef(err)
			}
			return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
				switch r.Kind {
				case ref.Task:
					return showTask(ctx, e, db, r.Task)
				case ref.Epic:
					return showEpic(ctx, e, db, r.Epic)
				case ref.Story:
					return showStory(ctx, e, db, r)
				case ref.Artifact:
					return showArtifact(ctx, e, db, r)
				}
				return refuse("usage", "unshowable reference")
			})
		},
		Help: helpShow,
	}}}
}

// artifactLineSQL renders one linked artifact as the spec's
// `class[@scope]:relpath (role)` line, `(role, archived)` when archived
// (§6.2, amendment `show-verbs-print-linked-artifacts`). The joined link
// table is aliased l in both callers.
const artifactLineSQL = `a.class || CASE WHEN a.scope <> '' THEN '@' || a.scope ELSE '' END
	|| ':' || a.relpath || ' (' || l.role
	|| CASE WHEN a.archived = 1 THEN ', archived' ELSE '' END || ')'`

func showTask(ctx context.Context, e *cli.Env, db *sql.DB, id int64) error {
	t, err := scanTask(ctx, db, id)
	if err != nil {
		return err
	}
	// The forward artifact lookup (amendment
	// `show-verbs-print-linked-artifacts`): R3's on-disk guarantee needs a
	// reader, or a linked ADR is invisible.
	arts, err := taskArtifactLines(ctx, db, id)
	if err != nil {
		return err
	}
	if e.JSON {
		doc := map[string]any{
			jsonRefKey: t.renderID, jsonTitleKey: t.Title,
			jsonStatusKey: t.Status, "note": t.Note, jsonParkedKey: t.Parked, jsonEpicKey: t.Epic,
			jsonArtifactsKey: arts,
		}
		// Conditional, unlike the three always-present empty keys above: a
		// non-duplicate carries no `dup_of` key at all (§6.2, amendment
		// `show-surfaces-what-the-row-stores`). The value is the `#NN` ref
		// string §4 fixes for JSON, not the integer.
		if t.dupOf.Valid {
			doc["dup_of"] = ref.TaskRef(t.dupOf.Int64)
		}
		return printJSON(e, doc)
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s %s [%s]", t.renderID, textrules.EscapeInvisible(t.Title), t.Status)
	if t.Epic != "" {
		_, _ = fmt.Fprintf(e.Stdout, " %s%s", epicPrefix, t.Epic)
	}
	// The predicate is the column, not the status: the CHECK at
	// internal/schema/ddl.sql:86 makes the two one, so testing `dup_of`
	// reports the fact R7 watches rather than the status meant to accompany
	// it. A parked DUPLICATE is impossible (the `parked` CHECK), so the
	// order against the token below is unobservable and is fixed here for
	// the code's reader alone.
	if t.dupOf.Valid {
		_, _ = fmt.Fprintf(e.Stdout, " dup-of:%s", ref.TaskRef(t.dupOf.Int64))
	}
	if t.Parked != "" {
		_, _ = fmt.Fprintf(e.Stdout, " parked:%s", t.Parked)
	}
	if t.Note != "" {
		_, _ = fmt.Fprintf(e.Stdout, "\n  note: %s", textrules.EscapeInvisible(t.Note))
	}
	_, _ = fmt.Fprintln(e.Stdout)
	for _, a := range arts {
		_, _ = fmt.Fprintf(e.Stdout, "  artifacts: %s\n", a)
	}
	return nil
}

// taskArtifactLines drains a task's linked artifacts, ordered class →
// scope → relpath (deterministic); empty slice, never nil, so --json
// marshals [] (the §6.1 posture of epic show's sections).
func taskArtifactLines(ctx context.Context, db *sql.DB, id int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+artifactLineSQL+`
		FROM task_artifacts l JOIN artifacts a ON a.id = l.artifact
		WHERE l.task = ? ORDER BY a.class, a.scope, a.relpath`, id)
	if err != nil {
		return nil, fmt.Errorf("artifacts: %w", err)
	}
	lines, err := drainStrings(rows, []string{}, "%s")
	if err != nil {
		return nil, err
	}
	return lines, nil
}

// epicHeader reads the fields §6.2's epic header carries, with the not-found
// refusal every reader of an epic reference gives. It is split out because
// `epic show`'s full rendering needs the header WITHOUT showEpic's artifact
// listing — that verb prints its own artifacts section, and a showEpic that
// listed them for it would print the same lines twice.
//
// created_at rides this SELECT rather than printEpicHeadline because that
// function is shared with `epic list` (amendment the-idle-anchor-has-a-reader
// leaves the listing untouched), and this query reaches exactly the two show
// arms and no third caller.
func epicHeader(ctx context.Context, db *sql.DB, slug string) (string, string, string, error) {
	var goal, status, createdAt string
	err := db.QueryRowContext(ctx, `SELECT goal, status, created_at FROM epics WHERE slug = ?`, slug).
		Scan(&goal, &status, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", refuse("not-found", "no epic %q", bounded(slug))
	}
	if err != nil {
		return "", "", "", fmt.Errorf("read epic: %w", err)
	}
	return goal, status, createdAt, nil
}

// printEpicHeadline writes that header: the reference, the status, the goal.
func printEpicHeadline(e *cli.Env, slug, status, goal string) {
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s [%s] %s\n", slug, status, textrules.EscapeInvisible(goal))
}

// printEpicCreatedAt writes the stored anchor verbatim, immediately below the
// headline and above every section: unbounded sections grow, and a field
// printed after them is read last on exactly the epic that most needs
// reading. The value is not reformatted, parsed or clipped — R10 compares
// the stored string, so any other rendering would name a value no rule uses.
func printEpicCreatedAt(e *cli.Env, createdAt string) {
	_, _ = fmt.Fprintf(e.Stdout, "  %s: %s\n", jsonCreatedAtKey, textrules.EscapeInvisible(createdAt))
}

func showEpic(ctx context.Context, e *cli.Env, db *sql.DB, slug string) error {
	goal, status, createdAt, err := epicHeader(ctx, db, slug)
	if err != nil {
		return err
	}
	// The forward artifact lookup, on the epic arm as on the task arm above
	// (task #110). §6.2's `show <ref>` row names tasks AND epics, and the
	// amendment `show-verbs-print-linked-artifacts` gives the reason for
	// both: R3's on-disk guarantee needs a reader, or a linked ADR is
	// invisible. The document below is map[string]any, not map[string]string,
	// because the previous type could not have carried the slice at all —
	// which is why the key was missing rather than empty.
	arts, err := epicArtifactLines(ctx, db, slug)
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]any{
			jsonEpicKey: slug, jsonGoalKey: goal, jsonStatusKey: status,
			jsonCreatedAtKey: createdAt, jsonArtifactsKey: arts,
		})
	}
	printEpicHeadline(e, slug, status, goal)
	printEpicCreatedAt(e, createdAt)
	for _, a := range arts {
		_, _ = fmt.Fprintf(e.Stdout, "  artifacts: %s\n", a)
	}
	return nil
}

// epicArtifactLines is taskArtifactLines against `epic_artifacts`: the same
// rendering, the same class → scope → relpath order, and the same empty
// slice rather than nil so `--json` marshals [] (the §6.1 posture).
func epicArtifactLines(ctx context.Context, db *sql.DB, slug string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+artifactLineSQL+`
		FROM epic_artifacts l JOIN artifacts a ON a.id = l.artifact
		WHERE l.epic = ? ORDER BY a.class, a.scope, a.relpath`, slug)
	if err != nil {
		return nil, fmt.Errorf("artifacts: %w", err)
	}
	lines, err := drainStrings(rows, []string{}, "%s")
	if err != nil {
		return nil, err
	}
	return lines, nil
}

func showStory(ctx context.Context, e *cli.Env, db *sql.DB, r ref.Ref) error {
	var title, status, dod, consumes, produces string
	err := db.QueryRowContext(ctx,
		`SELECT title, status, dod, consumes, produces FROM stories WHERE epic = ? AND id = ?`,
		r.Epic, r.Story).Scan(&title, &status, &dod, &consumes, &produces)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no story %s in epic %q", bounded(r.Story), bounded(r.Epic))
	}
	if err != nil {
		return fmt.Errorf("read story: %w", err)
	}
	episodes, err := storyEpisodes(ctx, db, r)
	if err != nil {
		return err
	}
	fields := storyFields(dod, consumes, produces)
	if e.JSON {
		doc := map[string]any{
			jsonEpicKey: r.Epic, jsonStoryKey: r.Story, jsonTitleKey: title, jsonStatusKey: status, "episodes": episodes,
		}
		for _, f := range fields {
			doc[f[0]] = f[1]
		}
		return printJSON(e, doc)
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s/%s [%s] %s\n", r.Epic, r.Story, status, textrules.EscapeInvisible(title))
	// Above the episodes: that list grows without bound over a story's life,
	// and a field printed after it walks off the screen at exactly the age
	// when the story is worth reading.
	for _, f := range fields {
		_, _ = fmt.Fprintf(e.Stdout, "  %s: %s\n", f[0], textrules.EscapeInvisible(f[1]))
	}
	for _, ep := range episodes {
		_, _ = fmt.Fprintf(e.Stdout, "  %d %s %s %s %s\n", ep.Seq, ep.Date, ep.State,
			textrules.EscapeInvisible(ep.Commits), textrules.EscapeInvisible(ep.Note))
	}
	return nil
}

// storyEpisode is one worklog row as `show <story-ref>` renders it. It was a
// function-local type until the story's stored fields joined the same two
// render arms; the drain moved out with it so showStory stays inside the
// complexity ceiling.
type storyEpisode struct {
	Seq     int64  `json:"seq"`
	Date    string `json:"date"`
	State   string `json:"state"`
	Commits string `json:"commits,omitempty"`
	Note    string `json:"note,omitempty"`
}

// storyEpisodes drains a story's worklog rows in seq order — stories show
// their episodes (§6.2). Empty slice, never nil, so --json marshals [] (the
// §6.1 posture epic show's sections and the artifact listings already keep;
// task #162 — the #110 fix applied it to artifacts and left this one
// section null).
func storyEpisodes(ctx context.Context, db *sql.DB, r ref.Ref) ([]storyEpisode, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT seq, date, state, commits, note FROM worklog
		 WHERE epic = ? AND story = ? ORDER BY seq`, r.Epic, r.Story)
	if err != nil {
		return nil, fmt.Errorf("read episodes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	episodes := []storyEpisode{}
	for rows.Next() {
		var ep storyEpisode
		if err := rows.Scan(&ep.Seq, &ep.Date, &ep.State, &ep.Commits, &ep.Note); err != nil {
			return nil, fmt.Errorf("read episodes: %w", err)
		}
		episodes = append(episodes, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read episodes: %w", err)
	}
	return episodes, nil
}

// storyFields is a story's three prose columns in the schema's own column
// order, kept only where non-empty (§6.2, amendment
// `show-surfaces-what-the-row-stores`): an absent field prints no line and
// carries no key, so a story with none renders as it did before the
// amendment. The values ride UNCLIPPED — §11.1's render bound sits on the
// channels that render automatically and in aggregate (`prime`, `STATE.md`,
// quoted values), and §11.1 itself names `show` as where this text is
// fetched per entity.
func storyFields(dod, consumes, produces string) [][2]string {
	all := [][2]string{{"dod", dod}, {"consumes", consumes}, {"produces", produces}}
	out := make([][2]string, 0, len(all))
	for _, f := range all {
		if f[1] != "" {
			out = append(out, f)
		}
	}
	return out
}

func showArtifact(ctx context.Context, e *cli.Env, db *sql.DB, r ref.Ref) error {
	var id int64
	err := db.QueryRowContext(ctx,
		`SELECT id FROM artifacts WHERE class = ? AND scope = ? AND relpath = ?`,
		r.Class, r.Scope, r.Rel).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no artifact %s", bounded(pos0(r)))
	}
	if err != nil {
		return fmt.Errorf("read artifact: %w", err)
	}
	// Reverse lookup: the tasks and epics linked to it (§6.2).
	tasks, err := linkedRefs(ctx, db,
		`SELECT '#' || task, role FROM task_artifacts WHERE artifact = ? ORDER BY task`, id)
	if err != nil {
		return err
	}
	epics, err := linkedRefs(ctx, db,
		`SELECT 'epic:' || epic, role FROM epic_artifacts WHERE artifact = ? ORDER BY epic`, id)
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]any{jsonArtifactKey: pos0(r), secTasks: tasks, secEpics: epics})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s\n  linked: %s\n", pos0(r), strings.Join(append(tasks, epics...), " "))
	return nil
}

// linkedRefs drains a (ref, role) reverse-lookup query.
func linkedRefs(ctx context.Context, db *sql.DB, q string, id int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, q, id)
	if err != nil {
		return nil, fmt.Errorf("reverse lookup: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var r, role string
		if err := rows.Scan(&r, &role); err != nil {
			return nil, fmt.Errorf("reverse lookup: %w", err)
		}
		out = append(out, r+":"+role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reverse lookup: %w", err)
	}
	return out, nil
}

func pos0(r ref.Ref) string {
	if r.Scope != "" {
		return r.Class + "@" + r.Scope + ":" + r.Rel
	}
	return r.Class + ":" + r.Rel
}

// refuseUnknownRef refuses a reference whose entity does not exist, with the
// message show prints for that kind (amendment
// a-trail-reader-refuses-a-reference-that-names-nothing, tasks #182 and
// #211). It switches on the kind exactly as show's dispatcher does and reads
// the OWNING TABLE, never the events trail: a non-terminal, worklog-less
// imported epic legitimately carries zero events (spec §6.2, the import row),
// so an events count would refuse a live entity. Syntax is the caller's to
// check first — a malformed reference never reaches here.
func refuseUnknownRef(ctx context.Context, db *sql.DB, r ref.Ref) error {
	switch r.Kind {
	case ref.Task:
		_, err := scanTask(ctx, db, r.Task)
		return err
	case ref.Epic:
		return checkEpicFilter(ctx, db, r.Epic)
	case ref.Story:
		return storyRefExists(ctx, db, r)
	case ref.Artifact:
		return artifactRefExists(ctx, db, r)
	}
	return nil
}

// storyRefExists is the existence-only read behind showStory's own lookup: the
// same row, the same refusal message, no columns nobody uses — the shape
// checkEpicFilter already carries beside epicHeader.
func storyRefExists(ctx context.Context, db *sql.DB, r ref.Ref) error {
	var one int
	err := db.QueryRowContext(ctx,
		`SELECT 1 FROM stories WHERE epic = ? AND id = ?`, r.Epic, r.Story).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no story %s in epic %q", bounded(r.Story), bounded(r.Epic))
	}
	if err != nil {
		return fmt.Errorf("read story: %w", err)
	}
	return nil
}

// artifactRefExists is the same existence-only read behind showArtifact's
// lookup, refusing the message that verb prints for a token no artifact row
// carries.
func artifactRefExists(ctx context.Context, db *sql.DB, r ref.Ref) error {
	var one int
	err := db.QueryRowContext(ctx,
		`SELECT 1 FROM artifacts WHERE class = ? AND scope = ? AND relpath = ?`,
		r.Class, r.Scope, r.Rel).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no artifact %s", bounded(pos0(r)))
	}
	if err != nil {
		return fmt.Errorf("read artifact: %w", err)
	}
	return nil
}

// ---- list / ready ----

func listVerb() cli.Verb {
	var status, epic string
	var parked, labels bool
	return cli.Verb{Name: "list", Subs: []cli.Sub{{
		Arity: 0, EpicFlags: []string{flagEpic},
		Usage: "list [--status S] [--epic SLUG] [--parked] [--labels] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&status, "status", "", "show only tasks in this status; an unknown status is refused")
			fs.StringVar(&epic, "epic", "", "show only tasks homed to this epic; an unknown epic is refused")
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
			return Read(context.Background(), func(ctx context.Context, db *sql.DB) error {
				if err := checkEpicFilter(ctx, db, epic); err != nil {
					return err
				}
				// v_backlog already hides LABEL (§5); --labels widens to the
				// raw table instead.
				q := `SELECT id, title, status, status_note, parked, COALESCE(epic,'') FROM tasks WHERE 1=1`
				if !labels {
					q += ` AND status <> 'LABEL'`
				}
				var args []any
				if status != "" {
					q += ` AND status = ?`
					args = append(args, status)
				}
				if epic != "" {
					q += ` AND epic = ?`
					args = append(args, epic)
				}
				if parked {
					q += ` AND parked <> ''`
				}
				q += ` ORDER BY id`
				return listQuery(ctx, e, db, q, args...)
			})
		},
		Help: helpList,
	}}}
}

// statusVocabulary is §5's closed task-status set, the domain `--status`
// filters over. It is spelled here as a slice rather than reusing the
// constants inline so the refusal can PRINT it.
var statusVocabulary = []string{
	statusOpen, statusInReview, statusTriage, statusDone, statusWontDo, statusDuplicate, statusLabel,
}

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

	return refuse("usage", "%q is not a task status; --status takes one of: %s",
		bounded(status), strings.Join(statusVocabulary, ", "))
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
				q := `SELECT id, title, status, status_note, parked, COALESCE(epic,'') FROM v_ready`
				var args []any
				if epic != "" {
					q += ` WHERE epic = ?`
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
		if err := rows.Scan(&t.ID, &t.Title, &t.Status, &t.Note, &t.Parked, &t.Epic); err != nil {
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
		}
		items := make([]item, 0, len(out))
		for _, t := range out {
			items = append(items, item{Ref: t.renderID, Title: t.Title, Status: t.Status, Parked: t.Parked, Epic: t.Epic})
		}
		return printJSON(e, items)
	}
	for _, t := range out {
		_, _ = fmt.Fprintf(e.Stdout, "%s %s [%s]\n", t.renderID, textrules.EscapeInvisible(t.Title), t.Status)
	}
	return nil
}

// ---- set-status ----

func setStatusVerb() cli.Verb {
	var note string
	var dupOfTok string
	return cli.Verb{Name: "set-status", Subs: []cli.Sub{{
		Arity: setStatusArity,
		Usage: "set-status <id> <STATUS> [--note N] [--dup-of <id>] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&note, "note", "", "status note (the owner verdict on IN-REVIEW exits)")
			fs.StringVar(&dupOfTok, "dup-of", "", "canonical task for DUPLICATE (#NN or NN)")
		},
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			id, err := taskID(pos[0])
			if err != nil {
				return err
			}
			dupOf, err := dupOfID(dupOfTok)
			if err != nil {
				return err
			}
			target := pos[len(pos)-1]
			if err := validateText("--note", note); err != nil {
				return err
			}
			var from string
			err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
				return setStatus(tx, id, target, note, dupOf, &from)
			})
			if err != nil {
				return err
			}
			if e.JSON {
				return printJSON(e, map[string]string{jsonRefKey: ref.TaskRef(id), "from": from, "to": target})
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s %s -> %s\n", ref.TaskRef(id), from, target)
			return nil
		},
		Help: helpSetStatus,
	}}}
}

// dupOfID reads `--dup-of` through the SAME §4 grammar the positional `<id>`
// reaches via taskID — the flag is the one place on this verb surface that
// takes a task reference, and it used to be a raw int64 the flag package
// parsed (task #103). That inverted §4: `#NN` is the reference form and the
// bare integer the shell concession, yet only the concession was accepted,
// and the rejection came from the flag package at exit 2 — the class §6.1
// reserves for a malformed invocation — while every other bad reference is a
// verb-body refusal at exit 1. It also broke a round trip: the dup-chain
// refusal renders its canonical as `#NN` and points the caller at this flag.
//
// The empty string is the absent-flag sentinel (§6.1 flag presence), so it
// yields 0 — the value duplicateTarget reads as "not given" — rather than a
// form refusal that would mask the missing-flag one.
func dupOfID(tok string) (int64, error) {
	if tok == "" {
		return 0, nil
	}

	return taskID(tok)
}

func setStatus(tx *sql.Tx, id int64, target, note string, dupOf int64, from *string) ([]Event, error) {
	ctx := context.Background()
	cur, err := scanTask(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	*from = cur.Status
	if err := screenSetStatus(id, cur.Status, target, note); err != nil {
		return nil, err
	}

	dupVal, err := duplicateTarget(ctx, tx, id, target, dupOf)
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE tasks SET status = ?, status_note = ?, dup_of = ?, parked = '', updated_at = ? WHERE id = ?`,
		target, note, dupVal, now(), id); err != nil {
		return nil, err //nolint:wrapcheck // the mapper reads the driver's constraint codes verbatim
	}
	events := []Event{{Entity: ref.TaskRef(id), Event: "set-status", Detail: note}}
	if cur.Parked != "" {
		// Any status transition clears parked automatically, and the
		// clearing is events-logged (§5.5).
		events = append(events, Event{Entity: ref.TaskRef(id), Event: evUnpark, Detail: autoUnparkDetail})
	}
	if target == statusDuplicate {
		if err := writeDuplicatesLink(ctx, tx, id, dupOf); err != nil {
			return nil, err
		}
	}
	return events, nil
}

// screenSetStatus runs every pre-write screen `set-status` owes, in the order
// that decides which one answers. The order is the whole content of this
// helper: the vocabulary screen stands first, because a token that is not a
// status at all is the least contingent fact about the invocation, and the
// note screens stand last, because they speak about a target the three above
// have already accepted.
//
// It exists as one function so `setStatus` reads as scan → screen → write
// rather than as a run of four identical error checks.
func screenSetStatus(id int64, cur, target, note string) error {
	if err := screenStatusTarget(id, target); err != nil {
		return err
	}

	if err := screenReopenEdge(id, cur, target); err != nil {
		return err
	}

	if err := screenLabelEdge(id, cur, target); err != nil {
		return err
	}

	return screenTransitionNote(id, target, note)
}

// screenStatusTarget refuses a `set-status` target the task vocabulary does
// not contain (task #285, the residue #28's batch left at this door). The
// positional used to ride straight into the UPDATE, where `tasks_transition`
// (internal/schema/ddl.sql:270-276) aborted on a NEW.status no task can
// carry and the driver's own text rode out verbatim — `illegal status
// transition NEEDS-TRIAGE -> BOGUS (1811)`, a trigger's string naming a
// status that is not one, no task, and an extended result code. The trigger
// stays the backstop for every other writer and for every matrix-illegal
// edge BETWEEN real statuses, which it still reports in its own voice.
//
// It stands FIRST among this verb's screens: a token that is not a status at
// all is the least contingent fact about the invocation, so it outranks the
// reopen edge, the LABEL edge and the note screens — the same order
// `checkStatusFilter` takes ahead of `checkLabelFilter` (whose comment says
// "vocabulary first, combination second"). It runs AFTER `scanTask`, so the
// missing-row door keeps its `not-found`, exactly as `park`'s did when its
// own pre-check landed.
//
// The message prints the vocabulary rather than the legal TARGETS: LABEL is
// a member the schema holds and the self-edge admits, and narrowing the
// printed set here would restate `screenLabelEdge`'s rule in a second place.
func screenStatusTarget(id int64, target string) error {
	if slices.Contains(statusVocabulary, target) {
		return nil
	}

	return refuseConstraint("%s cannot become %q: that is not a task status; the vocabulary is %s",
		ref.TaskRef(id), bounded(target), strings.Join(statusVocabulary, ", "))
}

// screenTransitionNote runs the two `--note` screens `set-status` owes, in
// the order that decides which one answers (amendment
// `a-given-flag-carries-text`).
//
// `requireClosingNote` runs FIRST, so a DONE/WONT-DO close carrying a blank
// `--note` keeps its own `constraint` class and its own message. Every other
// target reaches the second screen and takes `usage` — the IN-REVIEW exits
// to OPEN, NEEDS-TRIAGE and DUPLICATE included, where a whitespace-only note
// otherwise satisfies `tasks_inreview_exit_note`'s bare-emptiness WHEN
// clause and records an owner verdict that says nothing. An OMITTED `--note`
// reaches neither: on the IN-REVIEW exit it is still the trigger's refusal.
func screenTransitionNote(id int64, target, note string) error {
	if err := requireClosingNote(id, target, note); err != nil {
		return err
	}

	return refuseBlankGiven("set-status", flagNoteArg, note)
}

// screenReopenEdge refuses a terminal→OPEN `set-status` and hands the caller
// the verb whose job that is (task #98). It is the screen this file's other
// two stand beside, lifted out of setStatus unchanged when a third joined it.
//
// Both halves render the id the SAME way. The message used to open with
// `#NN` and close with a bare integer inside the command it hands the
// caller, so one sentence showed one task under two spellings; §4 makes
// `#NN` the output form and the bare integer an input concession, and a
// command a caller copies is output.
func screenReopenEdge(id int64, cur, target string) error {
	terminal := map[string]bool{statusDone: true, statusWontDo: true, statusDuplicate: true}
	if !terminal[cur] || target != statusOpen {
		return nil
	}

	return refuse("use-reopen", "%s is %s; terminal→OPEN is reopen's job: strk reopen %s --why ...",
		ref.TaskRef(id), cur, ref.TaskRef(id))
}

// screenLabelEdge refuses every `set-status` UPDATE into or out of the LABEL
// marker status (task #28). `tasks_transition`
// (internal/schema/ddl.sql:270-276) names LABEL in no clause in either
// direction, so the trigger already refuses these pairs — what it cannot do
// is say so in the caller's terms, and its text (illegal status transition
// LABEL -> OPEN) names two statuses and no task. The trigger stays the
// backstop for every other writer.
//
// The self-edge is DELIBERATELY not screened: the matrix's status-agnostic
// `OLD.status = NEW.status` clause admits LABEL→LABEL without naming it,
// that pair is what TC-TASK-55 pins as characterization, and this change
// composes messages rather than moving edges.
//
// It stands BEFORE screenTransitionNote, so a LABEL row asked to close with
// no `--note` takes the LABEL message rather than the missing-note one — the
// less contingent of the two facts, and the reason the ordering claim is
// about code rather than about SQLite's trigger order.
func screenLabelEdge(id int64, cur, target string) error {
	if cur == target || (cur != statusLabel && target != statusLabel) {
		return nil
	}

	return refuseConstraint(
		"%s is %s and cannot become %s: the LABEL marker status is entered only at creation, "+
			"and no verb moves a row into or out of it",
		ref.TaskRef(id), cur, target)
}

// requireClosingNote refuses a DONE/WONT-DO transition that carries no
// `--note`, naming the task, the status it was asked for, and the flag that
// supplies the note (task #96). The schema CHECK that demands a non-empty
// `tasks.status_note` on both closing statuses says the same thing and stays
// the backstop for every other writer; what it cannot do is say it in the
// caller's terms, and closure is the commonest refusal on this verb. The
// screen is `blankText`, not emptiness: a `--note` of nothing but whitespace
// satisfies that CHECK and records nothing, so it is refused here too.
//
// The check is race-free outside the transaction — both operands are the
// invocation's own — so it reads no row; the transition rules that DO read
// state (terminal→OPEN, the duplicate pairing) keep their place around it.
func requireClosingNote(id int64, target, note string) error {
	if target != statusDone && target != statusWontDo {
		return nil
	}
	if !blankText(note) {
		return nil
	}
	return refuseConstraint("%s → %s needs a closing note: re-run with --note saying why it closed",
		ref.TaskRef(id), target)
}

// writeDuplicatesLink seats the one `duplicates` edge a DUPLICATE task may
// carry (§5.6: `set-status --dup-of` is that type's single writer). It
// replaces rather than appends — task #93.
//
// The verb writes `tasks.dup_of` with an UPDATE, which is idempotent, and
// used to write the edge with a bare INSERT, which is not. Re-affirming
// DUPLICATE with a DIFFERENT `--dup-of` therefore left the superseded edge
// in place beside the new one: two `duplicates` rows against one `dup_of`,
// which is exactly the one-to-one correspondence R7 checks, so a lawful verb
// call turned the instance red and a fresh clone's `load` then refused it.
// Re-affirming the SAME target hit the composite PRIMARY KEY instead and
// surfaced the driver's raw `UNIQUE constraint failed: task_links…`.
//
// The DELETE is scoped by `from_task` + type, so it removes whatever edge
// the task carried whether or not it names today's target, and the pair runs
// inside the caller's transaction — the link is never observably absent, and
// a failure at either statement rolls the whole set-status back. It does not
// widen §5.6's writer set: `reopen` remains the verb that REMOVES the fact
// that a task is a duplicate; this removal is `set-status` maintaining its
// own edge across a rewrite of `dup_of` it performs in the same statement
// pair.
func writeDuplicatesLink(ctx context.Context, tx *sql.Tx, id, dupOf int64) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM task_links WHERE from_task = ? AND type = 'duplicates'`, id); err != nil {
		return err //nolint:wrapcheck // constraint codes ride to the mapper
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO task_links (from_task, to_task, type) VALUES (?, ?, 'duplicates')`,
		id, dupOf); err != nil {
		return err //nolint:wrapcheck // constraint codes ride to the mapper
	}

	return nil
}

// duplicateTarget validates the --dup-of pairing and the no-chains rule
// (§5.5; re-checked by R7), in both directions: the canonical must not
// itself be DUPLICATE, and the task being marked must not already be
// someone's canonical — either write would leave a dup_of pointing at a
// DUPLICATE task, which R7 flags and a fresh clone's `load` then refuses.
func duplicateTarget(ctx context.Context, tx *sql.Tx, id int64, target string, dupOf int64) (any, error) {
	if target != statusDuplicate {
		if dupOf != 0 {
			return nil, refuse("usage", "--dup-of only accompanies DUPLICATE")
		}
		return nil, nil //nolint:nilnil // a NULL dup_of is the value
	}
	if dupOf == 0 {
		return nil, refuse("usage", "DUPLICATE requires --dup-of <id>")
	}
	canon, err := scanTask(ctx, tx, dupOf)
	if err != nil {
		return nil, err
	}
	if canon.Status == statusDuplicate {
		return nil, refuse("dup-chain", "%s is itself DUPLICATE; point --dup-of at its canonical instead",
			ref.TaskRef(dupOf))
	}
	var dep int64
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM tasks WHERE dup_of = ? ORDER BY id LIMIT 1`, id).Scan(&dep)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Not a canonical; free to become DUPLICATE.
	case err != nil:
		return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
	default:
		return nil, refuse("dup-chain",
			"%s is %s's canonical; marking it DUPLICATE would form a chain — reopen %s first",
			ref.TaskRef(id), ref.TaskRef(dep), ref.TaskRef(dep))
	}
	if err := refuseForwardDupOf(id, dupOf); err != nil {
		return nil, err
	}
	return dupOf, nil
}

// refuseForwardDupOf keeps the canonical the OLDER task (task #152).
// `dup_of` is a plain FK and the serializer emits `tasks` in id order, so a
// row pointing at a HIGHER id is one the loader meets before its target
// exists: the verb exited 0, its tail refreshed the tracked dump, and that
// dump no longer rebuilt — `FOREIGN KEY constraint failed (787)`, R1 red,
// and no verb able to repair the dump a fresh clone would be handed. The
// import door has refused the same shape since task #8
// (docs/migration-guide.md §3); this is that bound at the verb door, where
// the refusal can also say which way round the pair goes.
//
// It runs LAST of the pairing checks: the two `dup-chain` refusals guard
// R7's invariant over the stored graph — whether the fact may be recorded at
// all — while this one guards only the direction in which a recordable fact
// is written, and a caller who has both problems is better served by the
// deeper one first.
func refuseForwardDupOf(id, dupOf int64) error {
	if dupOf <= id {
		return nil
	}
	return refuse("dup-forward",
		"%s cannot duplicate the later %s: the tracked dump inserts tasks in id order, "+
			"so a dup_of pointing forward produces a dump that does not rebuild — "+
			"mark %s the duplicate of %s instead",
		ref.TaskRef(id), ref.TaskRef(dupOf), ref.TaskRef(dupOf), ref.TaskRef(id))
}

// ---- reopen ----

func reopenVerb() cli.Verb {
	var why string
	return cli.Verb{Name: evReopen, Subs: []cli.Sub{{
		Arity: 1,
		Usage: "reopen <id> --why TEXT [--json]",
		Flags: func(fs *flag.FlagSet) { fs.StringVar(&why, "why", "", "the reopen reason (required)") },
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			id, err := taskID(pos[0])
			if err != nil {
				return err
			}
			if blankText(why) {
				return refuse("usage", "reopen requires --why carrying text")
			}
			if err := validateText("--why", why); err != nil {
				return err
			}
			err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
				return reopenTask(tx, id, why)
			})
			if err != nil {
				return err
			}
			if e.JSON {
				return printJSON(e, map[string]string{jsonRefKey: ref.TaskRef(id), "to": statusOpen})
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s reopened\n", ref.TaskRef(id))
			return nil
		},
		Help: helpReopen,
	}}}
}

// reopenTask is the sanctioned terminal→OPEN path (§6.2).
func reopenTask(tx *sql.Tx, id int64, why string) ([]Event, error) {
	ctx := context.Background()
	cur, err := scanTask(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if err := refuseTerminalEpicOfTask(ctx, tx, id, evReopen); err != nil {
		return nil, err
	}
	switch cur.Status {
	case statusDone, statusWontDo:
		// Reopenable.
	case statusDuplicate:
		// reopen is the sole remover of the duplicates link (§5.6); the
		// link tables carry no delete trigger by amendment — relations,
		// not history, with the events trail as the audit.
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM task_links WHERE from_task = ? AND type = 'duplicates'`, id); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
	default:
		return nil, refuse("not-terminal", "%s is %s; reopen only reopens terminal tasks",
			ref.TaskRef(id), cur.Status)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE tasks SET status = 'OPEN', status_note = ?, dup_of = NULL, parked = '',
		 updated_at = ? WHERE id = ?`,
		why, now(), id); err != nil {
		return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
	}
	events := []Event{{Entity: ref.TaskRef(id), Event: evReopen, Detail: why}}
	// The UPDATE above clears `parked` exactly as set-status's does, and
	// §5.5's rule is stated for every status transition without exception,
	// so the clearing is logged here too — task #104. The branch is
	// DEFENSIVE: the CHECK `parked = '' OR status IN ('OPEN','NEEDS-TRIAGE')`
	// forbids a parked terminal task, reopen accepts terminal statuses only,
	// and neither `import` nor `load` can seat the combination, so `cur.Parked`
	// is empty on every reachable call today. It is written anyway because the
	// alternative is an events trail that silently under-reports the day one
	// of those doors moves; the unit case drives the branch directly.
	if cur.Parked != "" {
		events = append(events, Event{Entity: ref.TaskRef(id), Event: evUnpark, Detail: autoUnparkDetail})
	}

	return events, nil
}

// ---- park / unpark ----

func parkVerb() cli.Verb {
	var why string
	return cli.Verb{Name: evPark, Subs: []cli.Sub{{
		Arity: 1,
		Usage: "park <id> --why TEXT [--json]",
		Flags: func(fs *flag.FlagSet) { fs.StringVar(&why, "why", "", "the deferral reason (required)") },
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			id, err := taskID(pos[0])
			if err != nil {
				return err
			}
			if blankText(why) {
				return refuse("usage", "park requires --why carrying text")
			}
			if err := validateText("--why", why); err != nil {
				return err
			}
			err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
				// The status pre-check (task #28, amendment
				// `three-doors-compose-the-refusal-the-driver-used-to-print`).
				// The parked CHECK (internal/schema/ddl.sql:89) used to speak
				// for this door, echoing its own predicate source and naming
				// no task; it stays as the backstop that binds every writer.
				// scanTask is set-status's reader, and its not-found refusal
				// carries the SAME bytes the rows-affected sweep below emits,
				// so the missing-row case moves a layer without moving an
				// observable.
				cur, scanErr := scanTask(context.Background(), tx, id)
				if scanErr != nil {
					return nil, scanErr
				}
				if !slices.Contains(parkableStatuses, cur.Status) {
					return nil, refuseConstraint(
						"%s is %s and cannot be parked: a task carries a parked reason only while it is %s",
						ref.TaskRef(id), cur.Status, strings.Join(parkableStatuses, " or "))
				}
				res, execErr := tx.ExecContext(context.Background(),
					`UPDATE tasks SET parked = ?, updated_at = ? WHERE id = ?`, why, now(), id)
				if execErr != nil {
					return nil, execErr //nolint:wrapcheck // the parked-only-on-open CHECK speaks through the mapper
				}
				// Task #94's rows-affected sweep: no row matched means no
				// such task, and the `park` events row would name an entity
				// R8 cannot resolve.
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, refuse("not-found", "no task %s", ref.TaskRef(id))
				}
				return []Event{{Entity: ref.TaskRef(id), Event: evPark, Detail: why}}, nil
			})
			if err != nil {
				return err
			}
			if e.JSON {
				return printJSON(e, map[string]string{
					jsonRefKey: ref.TaskRef(id), jsonActionKey: evPark, jsonParkedKey: why,
				})
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s parked (leaves the ready frontier, keeps its status)\n", ref.TaskRef(id))
			return nil
		},
		Help: helpPark,
	}}}
}

func unparkVerb() cli.Verb {
	return cli.Verb{Name: "unpark", Subs: []cli.Sub{{
		Arity: 1,
		Usage: "unpark <id> [--json]",
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			id, err := taskID(pos[0])
			if err != nil {
				return err
			}
			err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
				res, execErr := tx.ExecContext(context.Background(),
					`UPDATE tasks SET parked = '', updated_at = ? WHERE id = ?`, now(), id)
				if execErr != nil {
					return nil, execErr //nolint:wrapcheck // constraint codes ride to the mapper
				}
				// Task #94's rows-affected sweep, same reading as `park`'s:
				// an UPDATE that matched nothing unparked nothing.
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, refuse("not-found", "no task %s", ref.TaskRef(id))
				}
				return []Event{{Entity: ref.TaskRef(id), Event: evUnpark, Detail: ""}}, nil
			})
			if err != nil {
				return err
			}
			if e.JSON {
				// The empty `parked` mirrors the column the verb cleared, as
				// `park`'s document mirrors the value it wrote.
				return printJSON(e, map[string]string{
					jsonRefKey: ref.TaskRef(id), jsonActionKey: evUnpark, jsonParkedKey: "",
				})
			}
			_, _ = fmt.Fprintf(e.Stdout, "%s unparked\n", ref.TaskRef(id))
			return nil
		},
		Help: helpUnpark,
	}}}
}

// ---- edit ----

// editPrefix bounds the old→new values an edit event records (§5.9): edit
// is ungated and its fields are unbounded prose, so events carry pointers,
// not archives — the full new value lives in the entity row and every
// dump, the full old value in the prior committed dump.
const editPrefix = 40

// bounded is the project's one truncation. Besides the edit events above it
// bounds the values `import`'s identifier refusals quote back (task #63),
// the value `config set` quotes in a domain refusal (task #131), and every
// refusal that echoes an argv identifier — a slug, a story id, an artifact
// reference, a flag token (task #73) — whether or not the tracker resolved
// it to a row: what the message repeats is the ARGV value either way, so
// the sink is the same — a message an agent reads rather than a row it
// stores. A refusal that quotes a STORED value is not this: the row's own
// length is the tracker's to bound, elsewhere.
//
// It cuts by RUNE, the way internal/pathroot's Quote and the load parser's
// clip do: the inputs are corpus- and argv-supplied text, and a multi-byte
// character cut in half turns the row or the report into invalid UTF-8. For
// ASCII — every value the fixtures carry — the two spellings agree.
func bounded(s string) string {
	runes := []rune(s)
	if len(runes) <= editPrefix {
		return s
	}
	return string(runes[:editPrefix]) + "…"
}

// storedSlug / storedStoryID are the OTHER tier §11.1 fixes: a message
// quoting an identifier read from a ROW clips it at that identifier's own §4
// bound, never at `bounded`'s argv 40. The distinction is the spec's and is
// load-bearing in both directions — extending the 40 to stored values would
// clip a lawful 50-rune slug out of a command the message tells the reader to
// run, while leaving a stored value unclipped is the flood §8.5's door lets
// through.
func storedSlug(s string) string { return textrules.Clip(s, textrules.SlugMax) }

func storedStoryID(s string) string { return textrules.Clip(s, textrules.StoryIDMax) }

func editVerb() cli.Verb {
	var f editFields
	return cli.Verb{Name: nameEdit, Subs: []cli.Sub{{
		Arity: 1, EpicFlags: []string{flagEpic},
		Usage: "edit <ref> [--title T] [--note N] [--append-note N] [--goal G] [--dod D] [--consumes C]" +
			" [--produces P] [--epic SLUG|--detach] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&f.title, "title", "", "new title (tasks, stories)")
			fs.StringVar(&f.note, flagNote, "", "new status note — REPLACES the stored note (tasks)")
			fs.StringVar(&f.appendNote, flagAppendNote, "",
				"append to the status note after a ` --- ` separator (tasks)")
			fs.StringVar(&f.epic, "epic", "", "re-home to this epic (tasks)")
			fs.BoolVar(&f.detach, "detach", false, "detach the task from its epic (tasks)")
			fs.StringVar(&f.goal, "goal", "", "new goal (epics)")
			fs.StringVar(&f.dod, "dod", "", "new DoD — a command or invariant, never prose (stories)")
			fs.StringVar(&f.consumes, "consumes", "", "what the story consumes (stories)")
			fs.StringVar(&f.produces, "produces", "", "what the story produces (stories)")
		},
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			r, err := ref.Parse(pos[0])
			if err != nil {
				return refuseBadRef(err)
			}
			return runEdit(e, r, f)
		},
		Help: helpEdit,
	}}}
}

// editFields carries every edit flag; each ref kind consumes its own
// subset and refuses the others' (§6.2 — fields and re-homing, never
// statuses).
type editFields struct {
	title, note, epic             string
	appendNote                    string
	detach                        bool
	goal, dod, consumes, produces string
}

func runEdit(e *cli.Env, r ref.Ref, f editFields) error {
	if err := f.validate(); err != nil {
		return err
	}
	switch r.Kind {
	case ref.Task:
		return editTaskBranch(e, r, f)
	case ref.Epic:
		if err := refuseCrossDomain(f.crossDomainForEpic()); err != nil {
			return err
		}
		// Bare `== ""` here and at the three presence tests below — the
		// story branch's flag gate, editStory's per-field application and
		// validateEdit's task gate — deliberately (task #163): on `edit`
		// the empty string IS the absent-flag sentinel, and a value
		// carrying no text never reaches these lines, editFields.validate
		// and validateEdit having refused it at the door.
		if f.goal == "" {
			return refuse("usage", "editing an epic takes %s", flagGoalArg)
		}
		return editEpicGoal(e, r.Epic, f.goal)
	case ref.Story:
		return editStoryFields(e, r, f)
	case ref.Artifact:
		return refuse("usage", "artifacts have no editable fields; move the file and re-link, or archive it")
	}
	return refuse("usage", "uneditable reference")
}

// validate screens every free-text operand every ref kind may carry. `--title`
// is here rather than in validateEdit because two kinds now take it — tasks
// and, since `story-titles-are-editable`, stories.
//
// Two screens run per flag: §8.1's control-character gate, and task #163's
// blank-overwrite gate. The second belongs HERE rather than at the
// presence tests below because on this verb the empty string is the
// absent-flag sentinel, so a whitespace-only value is not "no flag given" —
// it is a field flag given with nothing in it, which every branch would
// otherwise apply, replacing a recorded value with blanks.
func (f editFields) validate() error {
	for _, pair := range [][2]string{
		{flagTitleArg, f.title},
		{flagGoalArg, f.goal},
		{flagDodArg, f.dod},
		{flagConsumesArg, f.consumes},
		{flagProducesArg, f.produces},
	} {
		if err := validateText(pair[0], pair[1]); err != nil {
			return err
		}
		if err := refuseBlankOverwrite(pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

// crossDomain is one branch's foreign-flag screen: the flags that ref kind
// does not read, and whether the invocation supplied any of them.
//
// `edit` declares every field flag of every kind on one FlagSet — the
// dispatcher has no per-kind view — so each branch owns the screening of the
// flags it does not read. Only the TASK branch used to do it (task #162): a
// story `edit` carrying `--goal`, `--note`, `--epic` or `--detach` exited 0
// having applied its own flags and dropped the rest without a word, and an
// epic `edit` did the same for everything but `--goal` — the silent-drop
// defect the amendment `story-titles-are-editable` removed for `--title`
// alone, still standing for seven flags on two branches.
//
// The message names the branch's WHOLE foreign set, not the subset supplied,
// because that is the task branch's wording and because the set is what the
// caller needs: the next command is written against the flags this kind
// takes, and a list that shrinks with the mistake teaches nothing about the
// rest.
type crossDomain struct {
	kind  string
	flags []string
	given bool
}

// refuseCrossDomain is the ONE refusal all three branches give, in the
// wording the task branch shipped with.
func refuseCrossDomain(c crossDomain) error {
	if !c.given {
		return nil
	}

	return refuse("usage", "%s do not apply to %s", strings.Join(c.flags, "/"), c.kind)
}

// A value flag counts as given when it is non-empty and a boolean when it is
// set — §6.1's flag-presence rule for this verb.
func (f editFields) crossDomainForTask() crossDomain {
	return crossDomain{
		kind:  "a task",
		flags: []string{flagGoalArg, flagDodArg, flagConsumesArg, flagProducesArg},
		given: f.goal != "" || f.dod != "" || f.consumes != "" || f.produces != "",
	}
}

func (f editFields) crossDomainForStory() crossDomain {
	return crossDomain{
		kind:  "a story",
		flags: []string{flagGoalArg, flagNoteArg, flagAppendNoteArg, flagEpicArg, flagDetachArg},
		given: f.goal != "" || f.note != "" || f.appendNote != "" || f.epic != "" || f.detach,
	}
}

func (f editFields) crossDomainForEpic() crossDomain {
	return crossDomain{
		kind: "an epic",
		flags: []string{
			flagTitleArg, flagNoteArg, flagAppendNoteArg, flagDodArg,
			flagConsumesArg, flagProducesArg, flagEpicArg, flagDetachArg,
		},
		given: f.title != "" || f.note != "" || f.appendNote != "" || f.dod != "" || f.consumes != "" ||
			f.produces != "" || f.epic != "" || f.detach,
	}
}

func editTaskBranch(e *cli.Env, r ref.Ref, f editFields) error {
	if err := refuseCrossDomain(f.crossDomainForTask()); err != nil {
		return err
	}
	if err := validateEdit(f.title, f.note, f.appendNote, f.epic, f.detach); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		return editTask(tx, r.Task, f.title, f.note, f.appendNote, f.epic, f.detach)
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{jsonRefKey: ref.TaskRef(r.Task), jsonActionKey: evEdit})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s edited\n", ref.TaskRef(r.Task))
	return nil
}

func editEpicGoal(e *cli.Env, slug, goal string) error {
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		if err := refuseTerminalEpic(ctx, tx, slug, "edit --goal"); err != nil {
			return nil, err
		}
		var old string
		if err := tx.QueryRowContext(ctx, `SELECT goal FROM epics WHERE slug = ?`, slug).Scan(&old); err != nil {
			return nil, refuse("not-found", "no epic %q", bounded(slug))
		}
		if _, err := tx.ExecContext(ctx, `UPDATE epics SET goal = ? WHERE slug = ?`, goal, slug); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		return []Event{{
			Entity: epicPrefix + slug, Event: evEdit,
			Detail: fmt.Sprintf("goal: %s→%s", bounded(old), bounded(goal)),
		}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{jsonEpicKey: slug, jsonActionKey: evEdit})
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s edited\n", slug)
	return nil
}

// editStoryFields is the story branch of `edit`: the flag-presence gate, then
// the write.
//
// `--title` is a story flag as well as a task one (amendment
// `story-titles-are-editable`, task #95). It used to be accepted and then
// never read: a call that also carried one of the other three exited 0 having
// changed everything but the title, and one that carried `--title` alone was
// refused as if no field flag had been given — so a story title had no
// correction path at any door. The refusal names all four flags for the same
// reason it named three before: it is what the caller's next command needs.
func editStoryFields(e *cli.Env, r ref.Ref, f editFields) error {
	if err := refuseCrossDomain(f.crossDomainForStory()); err != nil {
		return err
	}
	if f.title == "" && f.dod == "" && f.consumes == "" && f.produces == "" {
		return refuse("usage", "editing a story takes %s",
			strings.Join([]string{flagTitleArg, flagDodArg, flagConsumesArg, flagProducesArg}, "/"))
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		return editStory(context.Background(), tx, r, f)
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{
			jsonEpicKey: r.Epic, jsonStoryKey: r.Story, jsonActionKey: evEdit,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s/%s edited\n", r.Epic, r.Story)
	return nil
}

// editStory rewrites a story's `title`/`dod`/`consumes`/`produces` and logs
// each change as `col: old→new`, BOTH operands bounded — §5.9's `detail`
// contract, which the epic-goal and task paths already keep and this one
// did not (task #102). The prior value is read inside the same
// transaction: where `import` seeded the field it wrote no per-story
// creation event, so after one edit the events trail was the only place
// the superseded value could still be pointed at, and it held nothing.
//
// `title` joined the list with the amendment `story-titles-are-editable`
// (task #95) and is the same kind of field to this function: a value flag
// that counts as given only when non-empty (§6.1 flag presence), applied
// where given, and recorded old→new. It takes NO per-field equality test,
// exactly as the other three do not: a `no-change` refusal on this branch
// would be a second contract to write, and the branch either has one for
// every field or for none.
func editStory(ctx context.Context, tx *sql.Tx, r ref.Ref, f editFields) ([]Event, error) {
	if err := refuseTerminalEpic(ctx, tx, r.Epic, "editing a story"); err != nil {
		return nil, err
	}
	var was struct{ title, dod, consumes, produces string }
	err := tx.QueryRowContext(ctx,
		`SELECT title, dod, consumes, produces FROM stories WHERE epic = ? AND id = ?`,
		r.Epic, r.Story).Scan(&was.title, &was.dod, &was.consumes, &was.produces)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, refuse("not-found", "no story %s in epic %q", bounded(r.Story), bounded(r.Epic))
	}
	if err != nil {
		return nil, fmt.Errorf("read story: %w", err)
	}
	var changes []string
	for _, fld := range []struct{ col, old, val string }{
		{jsonTitleKey, was.title, f.title},
		{"dod", was.dod, f.dod},
		{"consumes", was.consumes, f.consumes},
		{"produces", was.produces, f.produces},
	} {
		if fld.val == "" {
			continue
		}
		//nolint:gosec // the column name comes from the fixed list above
		q := "UPDATE stories SET " + fld.col + " = ? WHERE epic = ? AND id = ?"
		res, err := tx.ExecContext(ctx, q, fld.val, r.Epic, r.Story)
		if err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, refuse("not-found", "no story %s in epic %q", bounded(r.Story), bounded(r.Epic))
		}
		changes = append(changes, fmt.Sprintf("%s: %s→%s", fld.col, bounded(fld.old), bounded(fld.val)))
	}
	return []Event{{
		Entity: epicPrefix + r.Epic + "/" + r.Story, Event: evEdit,
		Detail: strings.Join(changes, "; "),
	}}, nil
}

// screenEditNotes screens the task branch's TWO note doors — the amendment
// `edit-gains-append-note` (task #272) made `--note` a pair — and refuses
// the pair supplied together.
//
// Both take §8.1's control-character and UTF-8 gates, and both take the
// blank-overwrite screen editFields.validate runs on the other five field
// flags (task #163): they write the same column, so a whitespace-only value
// erases a recorded value at either door. `--epic` takes neither: it is a
// slug, whose domain the epic lookup and the foreign key answer for.
//
// The mutual exclusion is last, so a value that is malformed at §8.1's gate
// is named as malformed rather than as the second half of a bad pair.
func screenEditNotes(note, appendNote string) error {
	for _, f := range [][2]string{{flagNoteArg, note}, {flagAppendNoteArg, appendNote}} {
		if err := validateText(f[0], f[1]); err != nil {
			return err
		}
		if err := refuseBlankOverwrite(f[0], f[1]); err != nil {
			return err
		}
	}
	if note != "" && appendNote != "" {
		return refuse("usage", "%s and %s are mutually exclusive", flagNoteArg, flagAppendNoteArg)
	}

	return nil
}

// validateEdit gates the task half's flag combinations. `--title`'s text is
// screened by editFields.validate, which runs ahead of every branch.
func validateEdit(title, note, appendNote, epic string, detach bool) error {
	if err := screenEditNotes(note, appendNote); err != nil {
		return err
	}
	if err := validateText(flagEpicArg, epic); err != nil {
		return err
	}
	if epic != "" && detach {
		return refuse("usage", "--epic and --detach are mutually exclusive")
	}
	if title == "" && note == "" && appendNote == "" && epic == "" && !detach {
		return refuse("usage", "edit needs at least one field flag")
	}
	return nil
}

func editTask(tx *sql.Tx, id int64, title, note, appendNote, epic string, detach bool) ([]Event, error) {
	ctx := context.Background()
	cur, err := scanTask(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	// Attaching to a terminal epic re-opens close condition (4); detaching
	// is the repair and stays open.
	if epic != "" {
		if err := refuseTerminalEpic(ctx, tx, epic, "edit --epic"); err != nil {
			return nil, err
		}
	}
	set, args, changes := editSet(cur, title, note, appendNote, epic, detach)
	if len(set) == 0 {
		return nil, refuse("no-change", "nothing to edit on %s", ref.TaskRef(id))
	}
	args = append(args, now(), id)
	//nolint:gosec // the SET list is built from fixed column fragments above
	q := "UPDATE tasks SET " + strings.Join(set, ", ") + ", updated_at = ? WHERE id = ?"
	if _, err := tx.ExecContext(ctx, q, args...); err != nil {
		return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
	}
	return []Event{{Entity: ref.TaskRef(id), Event: evEdit, Detail: strings.Join(changes, "; ")}}, nil
}

// noteSeparator joins a stored note and the text `--append-note` adds
// (amendment `edit-gains-append-note`, task #272). It is one INLINE token
// and no other: §8.1 refuses every C0 control character at every text door
// — "dump rows are one line each" — so `git notes append`'s blank-line
// convention is unrepresentable in this column. It carries no date either:
// the moment is already in `updated_at` and in the `edit` event's `at`, and
// a dated prefix inside the note is the author's to write.
const noteSeparator = " --- "

// editSet builds the changed-field SET fragments and their bounded
// old→new change records (§5.9).
//
// `--append-note` is sugar over this same write path: it resolves to the
// value `--note` would have carried — the stored note, the separator and
// the new text, or the new text alone when the column is empty — before the
// note branch below runs, so the events row's `note: old→new` shape and its
// 40-rune LOG bound are untouched by a growing column.
func editSet(cur taskRow, title, note, appendNote, epic string, detach bool) ([]string, []any, []string) {
	var set []string
	var args []any
	var changes []string
	if appendNote != "" {
		note = appendNote
		if cur.Note != "" {
			note = cur.Note + noteSeparator + appendNote
		}
	}
	if title != "" && title != cur.Title {
		set, args = append(set, "title = ?"), append(args, title)
		changes = append(changes, fmt.Sprintf("title: %s→%s", bounded(cur.Title), bounded(title)))
	}
	if note != "" && note != cur.Note {
		set, args = append(set, "status_note = ?"), append(args, note)
		changes = append(changes, fmt.Sprintf("note: %s→%s", bounded(cur.Note), bounded(note)))
	}
	switch {
	case detach:
		set = append(set, "epic = NULL")
		changes = append(changes, fmt.Sprintf("epic: %s→", bounded(cur.Epic)))
	case epic != "" && epic != cur.Epic:
		set, args = append(set, "epic = ?"), append(args, epic)
		changes = append(changes, fmt.Sprintf("epic: %s→%s", bounded(cur.Epic), bounded(epic)))
	}
	return set, args, changes
}

// taskID composes its own refusal rather than quoting ref.Parse's error,
// so it must bound the token itself — six doors (set-status, --dup-of,
// park, unpark and the three rel subs) echo this message (S7 close
// finding S7R-1).
func taskID(tok string) (int64, error) {
	r, err := ref.Parse(tok)
	if err != nil || r.Kind != ref.Task {
		return 0, refuse("usage", "%q is not a task id", bounded(tok))
	}
	return r.Task, nil
}
