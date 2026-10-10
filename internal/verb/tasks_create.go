package verb

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
)

// ---- create ----

func createVerb() cli.Verb {
	var title, status, note, epic, story, home string
	var label bool
	var depends, relates tokenList
	return cli.Verb{Name: "create", Subs: []cli.Sub{{
		Arity: 0, EpicFlags: []string{flagEpic},
		// The alternation names its default (§6.2's `create` row, amendment
		// `contract-answers-the-first-hour`): three statuses listed bare read
		// as if the first were the default, and it is not — bare `create`
		// lands NEEDS-TRIAGE.
		Usage: "create --title T [--status OPEN|IN-REVIEW|NEEDS-TRIAGE (default NEEDS-TRIAGE)]" +
			" [--note N] [--epic SLUG] [--story SID] [--label] [--home CLASS[@SCOPE]:RELPATH]" +
			" [--depends <id>]... [--relates <id>]... [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&title, "title", "", "the task title (required, must carry text)")
			fs.StringVar(&status, "status", "", "initial status: OPEN, IN-REVIEW or NEEDS-TRIAGE; absent lands NEEDS-TRIAGE")
			fs.StringVar(&note, flagNote, "", "the status note; the event trail keeps its first 40 runes")
			fs.StringVar(&epic, "epic", "", "home epic slug")
			fs.StringVar(&story, "story", "", "the story of --epic this task belongs to")
			fs.BoolVar(&label, "label", false, "create a LABEL marker row")
			fs.StringVar(&home, "home", "", "linked with role home under link's own rules; its row need not exist first")
			fs.Var(&depends, relDepends, "a task id the new one waits on (rel add <new> depends <id>); repeatable")
			fs.Var(&relates, relRelates, "a task id the new one relates to (rel add <new> relates <id>); repeatable")
		},
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			target, err := createTarget(title, note, epic, story, status, label)
			if err != nil {
				return err
			}
			args, err := createLinkArgs(home, &depends, &relates)
			if err != nil {
				return err
			}
			var id int64
			err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
				stamp := now()
				epicVal, storyVal, err := createPlacement(tx, epic, story)
				if err != nil {
					return nil, err
				}
				err = tx.QueryRowContext(context.Background(),
					`INSERT INTO tasks (title, status, status_note, epic, story, created_at, updated_at)
					 VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`,
					title, target, note, epicVal, storyVal, stamp, stamp).Scan(&id)
				if err != nil {
					return nil, fmt.Errorf("create: %w", err)
				}
				created := Event{Entity: ref.TaskRef(id), Event: evCreate, Detail: createDetail(title, note)}
				return seatLinks(tx, id, home != "", args, created)
			})
			if err != nil {
				return err
			}
			return printCreated(e, id)
		},
		Help: helpCreate,
	}}}
}

// printCreated prints create's whole success output, the new id (§6.2:
// "Prints `#NN`"). `--home` adds nothing to it in either form: the link is
// read where every link is, through `show` and the trail.
func printCreated(e *cli.Env, id int64) error {
	if e.JSON {
		return printJSON(e, map[string]string{jsonRefKey: ref.TaskRef(id)})
	}
	_, _ = fmt.Fprintln(e.Stdout, ref.TaskRef(id))
	return nil
}

// createHomeRef parses `--home`, which is `link <new id> <ref> --role home`
// run inside create's own write (§6.2, amendment
// `r13-watches-the-standalone-task`). Its argv refusals are raised where
// `link` raises its own — before the instance is opened — and behind
// create's own screens; the empty string is §6.1's absent flag.
func createHomeRef(home string) (ref.Ref, error) {
	if home == "" {
		return ref.Ref{}, nil
	}
	return creatingArtifactRef(home)
}

// seatHome links the task this transaction just inserted to its home through
// `link`'s own door, when `--home` was given, and returns the `create` event
// followed by the `link` event that door composed — the trail the two-step
// door produces. The link carries no note: the two-step call has no `--note`,
// and create's own is the status note. A refusal here aborts the
// transaction, so no task row lands.
func seatHome(ctx context.Context, tx *sql.Tx, id int64, given bool, home ref.Ref, created Event) ([]Event, error) {
	if !given {
		return []Event{created}, nil
	}
	linked, err := insertLink(ctx, tx, ref.Ref{Kind: ref.Task, Task: id}, home, roleHome, "")
	if err != nil {
		return nil, err
	}
	return append([]Event{created}, linked...), nil
}

// createPlacement checks the epic and story a new task is placed in and
// returns them as the INSERT binds them, NULL when absent.
func createPlacement(tx *sql.Tx, epic, story string) (any, any, error) {
	var epicVal, storyVal any
	if epic != "" {
		if err := refuseTerminalEpic(context.Background(), tx, epic, "create --epic"); err != nil {
			return nil, nil, err
		}
		epicVal = epic
	}
	if story != "" {
		if err := refuseMissingStory(context.Background(), tx, epic, story); err != nil {
			return nil, nil, err
		}
		storyVal = story
	}
	return epicVal, storyVal, nil
}

// seatLinks seats `--home`, then the relation flags, in create's write.
func seatLinks(tx *sql.Tx, id int64, homeGiven bool, a linkArgs, created Event) ([]Event, error) {
	events, err := seatHome(context.Background(), tx, id, homeGiven, a.home, created)
	if err != nil {
		return nil, err
	}
	return seatRelations(tx, id, events, a.depends, a.relates)
}

// seatRelations writes the edges `--depends` and `--relates` name, from the
// task this transaction just inserted, through `rel add`'s own door
// (amendment `create-records-its-relations`): the same checks, the same
// refusals, one `rel` event each after create's own events, in flag order,
// depends first. A refusal aborts the transaction, so no task row lands.
func seatRelations(tx *sql.Tx, id int64, events []Event, depends, relates []int64) ([]Event, error) {
	for _, edge := range []struct {
		typ string
		to  []int64
	}{{relDepends, depends}, {relRelates, relates}} {
		for _, to := range edge.to {
			added, err := relAddTx(tx, id, edge.typ, to, "")
			if err != nil {
				return nil, err
			}
			events = append(events, added...)
		}
	}
	return events, nil
}

// tokenList is a repeatable flag kept as typed, so the invocation journal
// records each occurrence as the caller wrote it (§6.1), joined by commas.
// An empty occurrence is §6.1's absent-flag sentinel and is not kept. The
// tokens are parsed as §4 task references in the verb body, where `rel add`
// parses its own, so a malformed id takes the same refusal and exit.
type tokenList []string

func (l *tokenList) String() string { return strings.Join(*l, ",") }

// Get makes the help page name the value a string, as it does --dup-of.
func (l *tokenList) Get() any { return l.String() }

func (l *tokenList) Set(tok string) error {
	if tok != "" {
		*l = append(*l, tok)
	}
	return nil
}

// linkArgs are create's parsed link flags: `--home`'s artifact and the
// relation flags' task ids.
type linkArgs struct {
	home             ref.Ref
	depends, relates []int64
}

// createLinkArgs parses `--home` and both relation flags, in that order,
// before the instance is opened.
func createLinkArgs(home string, depends, relates *tokenList) (linkArgs, error) {
	var a linkArgs
	var err error
	if a.home, err = createHomeRef(home); err != nil {
		return a, err
	}
	if a.depends, err = depends.taskIDs(); err != nil {
		return a, err
	}
	a.relates, err = relates.taskIDs()
	return a, err
}

func (l *tokenList) taskIDs() ([]int64, error) {
	ids := make([]int64, 0, len(*l))
	for _, tok := range *l {
		id, err := taskID(tok)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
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
// Title and note EACH ride bounded to the 40-rune prefix `edit` keeps
// (amendment exit-has-a-verb-and-the-trail-keeps-a-prefix, task #419,
// superseding create-notes-reach-the-trail's "the note rides unbounded"):
// the prefix still shows that a note existed and how it began, the full
// text lives in the row and in every dump committed while the row held it,
// and an edited note leaves at most a prefix at HEAD instead of its whole
// text — edit's own stated limitation, a value overwritten before any
// commit surviving only as its prefix (§8.3).
func createDetail(title, note string) string {
	// Bare `== ""`, deliberately (task #163): this branch RENDERS, it does
	// not gate. It decides whether the detail carries a note segment, and
	// `--note` is optional and non-destructive at creation — nothing it can
	// overwrite exists yet. Trimming here would put the stored column and
	// the events detail on two different readings of the same value.
	if note == "" {
		return bounded(title)
	}
	return bounded(title) + "; note: " + bounded(note)
}

// screenCreateText runs create's text doors: §8.1's gates on every free-text
// flag, the `--story` screen, and the two given-but-blank refusals.
func screenCreateText(title, note, epic, story string) error {
	for _, f := range [][2]string{{flagTitleArg, title}, {flagNoteArg, note}, {flagEpicArg, epic}, {flagStoryArg, story}} {
		if err := validateText(f[0], f[1]); err != nil {
			return err
		}
	}
	if err := screenStoryFlag(story, epic != ""); err != nil {
		return err
	}
	if blankText(title) {
		return refuse("usage", "create requires --title carrying text")
	}
	// `--title` keeps its own message: it is REQUIRED, so "requires --title
	// carrying text" is the true sentence there. `--note` is optional, so
	// its refusal names omission as the repair instead.
	return refuseBlankGiven("create", flagNoteArg, note)
}

// createTarget validates create's flags and resolves the initial status.
// Terminal statuses at creation exist only via import (§6.2): the flag's
// domain is the three non-terminal states, and LABEL has its own flag.
func createTarget(title, note, epic, story, status string, label bool) (string, error) {
	if err := screenCreateText(title, note, epic, story); err != nil {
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
