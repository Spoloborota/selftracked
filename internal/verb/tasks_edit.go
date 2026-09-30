package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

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
		Usage: "edit <ref> [--title T] [--note N] [--append-note N] [--goal G] [--dod D]" +
			" [--epic SLUG|--detach] [--story SID] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&f.title, "title", "", "new title (tasks, stories)")
			fs.StringVar(&f.note, flagNote, "", "new status note — REPLACES the stored note (tasks)")
			fs.StringVar(&f.appendNote, flagAppendNote, "",
				"append to the status note after a ` --- ` separator (tasks)")
			fs.StringVar(&f.epic, "epic", "", "re-home to this epic (tasks)")
			fs.BoolVar(&f.detach, "detach", false, "detach the task from its epic, clearing its story (tasks)")
			fs.StringVar(&f.story, "story", "", "attribute the task to this story of its epic (tasks)")
			fs.StringVar(&f.goal, "goal", "", "new goal (epics)")
			fs.StringVar(&f.dod, "dod", "", "new DoD — a command or invariant, never prose (stories)")
			fs.StringVar(&f.consumes, "consumes", "",
				"retired with its column in schema v3; refused on every reference — link the story's artifacts")
			fs.StringVar(&f.produces, "produces", "",
				"retired with its column in schema v3; refused on every reference — link the story's artifacts")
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
	title, note, epic, story      string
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

// A story reference lost `--consumes`/`--produces` with their columns
// (amendment `stories-link-their-artifacts`), so both joined its foreign set.
func (f editFields) crossDomainForStory() crossDomain {
	return crossDomain{
		kind: "a story",
		flags: []string{
			flagGoalArg, flagNoteArg, flagAppendNoteArg, flagEpicArg, flagDetachArg, flagStoryArg,
			flagConsumesArg, flagProducesArg,
		},
		given: f.goal != "" || f.note != "" || f.appendNote != "" || f.epic != "" || f.detach ||
			f.story != "" || f.consumes != "" || f.produces != "",
	}
}

func (f editFields) crossDomainForEpic() crossDomain {
	return crossDomain{
		kind: "an epic",
		flags: []string{
			flagTitleArg, flagNoteArg, flagAppendNoteArg, flagDodArg,
			flagConsumesArg, flagProducesArg, flagEpicArg, flagDetachArg, flagStoryArg,
		},
		given: f.title != "" || f.note != "" || f.appendNote != "" || f.dod != "" || f.consumes != "" ||
			f.produces != "" || f.epic != "" || f.detach || f.story != "",
	}
}

func editTaskBranch(e *cli.Env, r ref.Ref, f editFields) error {
	if err := refuseCrossDomain(f.crossDomainForTask()); err != nil {
		return err
	}
	if err := validateEdit(f.title, f.note, f.appendNote, f.epic, f.story, f.detach); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		return editTask(tx, r.Task, f)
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
// never read: a call that also carried one of the other field flags exited 0
// having changed everything but the title, and one that carried `--title`
// alone was refused as if no field flag had been given — so a story title
// had no correction path at any door. The refusal names every flag the
// branch takes, because it is what the caller's next command needs; since
// schema v3 that is `--title` and `--dod` (amendment
// `stories-link-their-artifacts`).
func editStoryFields(e *cli.Env, r ref.Ref, f editFields) error {
	if err := refuseCrossDomain(f.crossDomainForStory()); err != nil {
		return err
	}
	if f.title == "" && f.dod == "" {
		return refuse("usage", "editing a story takes %s", strings.Join([]string{flagTitleArg, flagDodArg}, "/"))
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

// editStory rewrites a story's `title`/`dod` and logs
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
// exactly as `dod` does not: a `no-change` refusal on this branch
// would be a second contract to write, and the branch either has one for
// every field or for none.
func editStory(ctx context.Context, tx *sql.Tx, r ref.Ref, f editFields) ([]Event, error) {
	if err := refuseTerminalEpic(ctx, tx, r.Epic, "editing a story"); err != nil {
		return nil, err
	}
	var was struct{ title, dod string }
	err := tx.QueryRowContext(ctx,
		`SELECT title, dod FROM stories WHERE epic = ? AND id = ?`,
		r.Epic, r.Story).Scan(&was.title, &was.dod)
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
//
// `--story` and `--detach` are exclusive for `--epic`'s reason: `--detach`
// clears the story with the epic (amendment `tasks-carry-their-story`), so
// the pair asks for a story and for none in one command. Whether the task
// has an epic to scope `--story` by is only known from its row, so that
// half of the story screen runs inside the write.
func validateEdit(title, note, appendNote, epic, story string, detach bool) error {
	if err := screenEditNotes(note, appendNote); err != nil {
		return err
	}
	if err := screenEditHome(epic, story, detach); err != nil {
		return err
	}
	if title == "" && note == "" && appendNote == "" && epic == "" && story == "" && !detach {
		return refuse("usage", "edit needs at least one field flag")
	}
	return nil
}

// screenEditHome gates the task branch's three home flags: the text of the
// two values and the two exclusive pairs.
func screenEditHome(epic, story string, detach bool) error {
	if err := validateText(flagEpicArg, epic); err != nil {
		return err
	}
	if err := validateText(flagStoryArg, story); err != nil {
		return err
	}
	if epic != "" && detach {
		return refuse("usage", "--epic and --detach are mutually exclusive")
	}
	if story != "" && detach {
		return refuse("usage", "%s and %s are mutually exclusive: %s clears the story", flagStoryArg,
			flagDetachArg, flagDetachArg)
	}
	return nil
}

func editTask(tx *sql.Tx, id int64, f editFields) ([]Event, error) {
	ctx := context.Background()
	cur, err := scanTask(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	// Attaching to a terminal epic re-opens close condition (4); detaching
	// is the repair and stays open.
	if f.epic != "" {
		if err := refuseTerminalEpic(ctx, tx, f.epic, "edit --epic"); err != nil {
			return nil, err
		}
	}
	if err := screenStoryEdit(ctx, tx, cur, f); err != nil {
		return nil, err
	}
	set, args, changes := editSet(cur, f)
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
func editSet(cur taskRow, f editFields) ([]string, []any, []string) {
	title, note, appendNote, epic, detach := f.title, f.note, f.appendNote, f.epic, f.detach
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
	hSet, hArgs, hChanges := editHomeSet(cur, epic, f.story, detach)
	return append(set, hSet...), append(args, hArgs...), append(changes, hChanges...)
}

// editHomeSet is editSet's home half: `--detach` clears the epic and, with
// it, the story (amendment `tasks-carry-their-story`); `--epic` moves the
// epic; `--story` writes the story when it differs or when the epic moves
// under it.
func editHomeSet(cur taskRow, epic, story string, detach bool) ([]string, []any, []string) {
	var set []string
	var args []any
	var changes []string
	switch {
	case detach:
		set = append(set, "epic = NULL")
		changes = append(changes, fmt.Sprintf("epic: %s→", bounded(cur.Epic)))
		if cur.story != "" {
			set = append(set, "story = NULL")
			changes = append(changes, fmt.Sprintf("story: %s→", bounded(cur.story)))
		}
	case epic != "" && epic != cur.Epic:
		set, args = append(set, "epic = ?"), append(args, epic)
		changes = append(changes, fmt.Sprintf("epic: %s→%s", bounded(cur.Epic), bounded(epic)))
	}
	if story != "" && (story != cur.story || (epic != "" && epic != cur.Epic)) {
		set, args = append(set, "story = ?"), append(args, story)
		changes = append(changes, fmt.Sprintf("story: %s→%s", bounded(cur.story), bounded(story)))
	}
	return set, args, changes
}

// screenStoryEdit is the half of the `--story` screen that needs the row
// (amendment `tasks-carry-their-story`): `--story` re-homes the task inside
// the epic it has or is given on the same command, so a task with neither
// is refused `usage`, and a story that epic does not hold is `not-found`.
//
// It also refuses `--epic` alone on a task that carries a story (amendment
// `moving-the-epic-never-carries-the-story`): the stored id is scoped to
// the old epic, so keeping it would point at another epic's story of the
// same number or fail the (epic, story) foreign key, and dropping it would
// lose the attribution unannounced. The refusal names the two spellings
// that do say what happens to the story.
func screenStoryEdit(ctx context.Context, tx *sql.Tx, cur taskRow, f editFields) error {
	epic := cur.Epic
	if f.epic != "" {
		epic = f.epic
	}
	if f.story == "" {
		if f.epic != "" && f.epic != cur.Epic && cur.story != "" {
			return refuse("usage",
				"%s carries story %s of epic %q; move it with %s SLUG %s SID, or clear both with %s",
				ref.TaskRef(cur.ID), storedStoryID(cur.story), storedSlug(cur.Epic),
				flagEpicArg, flagStoryArg, flagDetachArg)
		}
		return nil
	}
	if err := screenStoryFlag(f.story, epic != ""); err != nil {
		return err
	}
	return refuseMissingStory(ctx, tx, epic, f.story)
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
