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
)

// ---- set-status ----

func setStatusVerb() cli.Verb {
	var note string
	var dupOfTok string
	return cli.Verb{Name: "set-status", Subs: []cli.Sub{{
		Arity: setStatusArity,
		Usage: "set-status <id> <STATUS> [--note N] [--dup-of <id>] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&note, "note", "",
				"status note — REPLACES the stored note, blanked when omitted (the owner verdict on IN-REVIEW exits)")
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

	return refuseConstraint("%s cannot become %q: that is not a task status; the vocabulary is %s. %s",
		ref.TaskRef(id), bounded(target), strings.Join(statusVocabulary, ", "), setStatusWay)
}

// setStatusWay is the sentence the target refusal adds after the vocabulary
// (amendment `the-tool-meets-the-agents-guesses`): a story's status moves by
// the story verbs, and parking is a verb of its own.
const setStatusWay = "A story moves by the story verbs (`strk story start SLUG SID`); " +
	"a task is parked by `strk park ID --why TEXT`"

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
