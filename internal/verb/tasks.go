package verb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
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
	// string, as storyFields already spells dod.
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
	flagTitleArg = "--title"
	flagGoalArg  = "--goal"
	flagDodArg   = "--dod"
	// `--consumes`/`--produces` lost their `stories` columns with schema v3
	// (amendment `stories-link-their-artifacts`). They stay declared so that
	// either one is the foreign-flag refusal §6.2's `edit` row contracts on
	// every reference kind, rather than an unknown-flag parse error.
	flagConsumesArg = "--consumes"
	flagProducesArg = "--produces"
	flagDetachArg   = "--detach"
	// flagStoryArg attributes a task to a story of its epic, on `create` and
	// on `edit`'s task branch (amendment `tasks-carry-their-story`).
	flagStoryArg = "--story"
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
		{StaleVerb(), GateVerb(), StateVerb(), PrimeVerb(), TelemetryVerb(), UninstallVerb()},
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
	ID     int64  `json:"ref"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Note   string `json:"note,omitempty"`
	Parked string `json:"parked,omitempty"`
	Epic   string `json:"epic,omitempty"`
	// EpicStatus is the epic's status when `ready` shows a row whose epic
	// is not ACTIVE (#389); empty everywhere else.
	EpicStatus string `json:"-"`
	dupOf      sql.NullInt64
	// story is unexported for dupOf's reason: `show` renders it literally
	// and `list` has its own item struct (amendment `tasks-carry-their-story`).
	story    string
	renderID string
}

// screenStoryFlag is the door check `create --story` and `edit --story`
// share: a given value must have §4's S<number> form, and — a story id
// being scoped to its epic — a caller that has no epic to scope it by is
// refused `usage` before any write (§6.2, amendment
// `tasks-carry-their-story`). hasEpic is whether the command itself names
// one; `edit` passes the row's epic too, since `--story` re-homes the task
// inside the epic it already has.
func screenStoryFlag(story string, hasEpic bool) error {
	if story == "" {
		return nil
	}
	// The shape test also refuses a blank value, which is no S<number>.
	if !ref.ValidStoryID(story) {
		return refuse("usage", "%s %q — a story id is S<number>", flagStoryArg, bounded(story))
	}
	if !hasEpic {
		return refuse("usage", "%s needs an epic: a story id is scoped to its epic, so give %s SLUG on the same command",
			flagStoryArg, flagEpicArg)
	}
	return nil
}

// refuseMissingStory names a story the epic does not hold as `not-found`,
// in the words the story `edit` branch already uses, rather than letting
// the (epic, story) foreign key fail inside the write.
func refuseMissingStory(ctx context.Context, tx interface {
	QueryRowContext(qctx context.Context, query string, args ...any) *sql.Row
}, epic, story string,
) error {
	var one int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM stories WHERE epic = ? AND id = ?`, epic, story).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("not-found", "no story %s in epic %q", bounded(story), bounded(epic))
	}
	if err != nil {
		return fmt.Errorf("read story: %w", err)
	}
	return nil
}

func scanTask(ctx context.Context, q interface {
	QueryRowContext(qctx context.Context, query string, args ...any) *sql.Row
}, id int64,
) (taskRow, error) {
	var t taskRow
	var epic sql.NullString
	err := q.QueryRowContext(ctx,
		`SELECT id, title, status, status_note, parked, COALESCE(epic, ''), COALESCE(story, ''), dup_of
		 FROM tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.Title, &t.Status, &t.Note, &t.Parked, &epic.String, &t.story, &t.dupOf)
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
