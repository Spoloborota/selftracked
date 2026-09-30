package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

const evCriteria = "criteria"

// subEdit is the correction subverb's name and its `action` value. It is
// deliberately NOT evEdit: that constant names the events family `edit
// --goal` writes on an `epic:` entity, while this write stays in the
// `criteria` family (amendment `a-criterion-can-be-corrected`).
const subEdit = "edit"

// metName is the `met` column's one spelling: it names the attesting
// subverb, the key both criteria writes carry in their success documents,
// and the column itself — three sites of one word.
const metName = "met"

// doorAdd and doorEdit are the two criterion-text write doors as an
// invocation spells them — the token their shared refusals quote back, so a
// message names the door the operator actually typed.
const (
	doorAdd  = "criteria add"
	doorEdit = "criteria edit"
)

// criterionTimeout bounds each runnable criterion (§6.2 "per-command
// timeout"): long enough for a test suite, short enough that a hung
// command cannot hang the close.
const criterionTimeout = 5 * time.Minute

// executeCriterion runs one `$ ` command through the shell from the repo
// root with inherited env. Threat model (§6.2, stated in code as the
// opening record demands): runnable criteria are shell commands from repo
// state — executing them is the same trust decision as running the
// repo's build/tests or its tracked hooks; a hostile branch already owns
// those surfaces, so criteria add no new one.
func executeCriterion(ctx context.Context, command string) (bool, string) {
	cctx, cancel := context.WithTimeout(ctx, criterionTimeout)
	defer cancel()
	//nolint:gosec // repo-state command by design; see the threat model above
	cmd := exec.CommandContext(cctx, "sh", "-c", command)
	out, err := cmd.CombinedOutput()
	detail := command
	if err != nil {
		detail += ": " + firstLine(string(out)) + " (" + err.Error() + ")"
		return false, detail
	}
	return true, detail
}

// evidenceClip bounds the captured line in RUNES, the unit every other clip
// in this codebase counts in (textrules.Clip). It replaces the raw 120-BYTE
// cut this site carried until amendment
// `the-evidence-sink-normalizes-what-it-captures`, which could fall inside a
// multi-byte rune and store a value the dump could not decode — task #107's
// class at the one clip site that did not go through the helper.
const evidenceClip = 120

// firstLine selects what a failing criterion's captured output contributes to
// its evidence, in the order the amendment makes normative: the RAW bytes are
// split on the first newline, the selected line is normalized, and only then
// is it clipped rune-safe.
//
// The split runs on raw bytes on purpose. ControlRune's set is the whole of
// C0 with no exemption, so a newline is itself a rejected rune and normalizing
// first would turn every line break in the capture into U+FFFD, leaving
// nothing to cut on. Splitting first is safe because 0x0a is never a UTF-8
// continuation byte, so an invalid sequence cannot hide a line break from the
// scan; and Go's range over a string yields byte indices that land on rune
// boundaries even over invalid input.
func firstLine(s string) string {
	line := s
	for i, r := range s {
		if r == '\n' {
			line = s[:i]
			break
		}
	}
	return textrules.Clip(textrules.Normalize(line), evidenceClip)
}

// CriteriaVerbs returns the S6 `criteria` catalog entry.
func CriteriaVerbs() []cli.Verb {
	var text, criterion, evidence, commits string
	return []cli.Verb{{Name: "criteria", Subs: []cli.Sub{
		{
			Name: subAdd, Arity: 1, EpicSlug: true, Usage: "criteria add SLUG --text|--criterion T [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.StringVar(&text, criterionName, "", "the criterion (prefix '$ ' makes it runnable)")
				fs.StringVar(&criterion, criterionAlias, "",
					"the same flag as --text, under the corpus's historical spelling")
			},
			Run: func(e *cli.Env, pos []string, fs *flag.FlagSet) error {
				value, flagName, err := criterionFlag(fs, doorAdd, text, criterion)
				if err != nil {
					return err
				}
				return criteriaAdd(e, pos[0], value, flagName)
			},
			Help: helpCriteriaAdd,
		},
		{
			Name: metName, Arity: pairArity, EpicSlug: true,
			Usage: "criteria met SLUG SEQ --evidence E [--commits RANGE] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.StringVar(&evidence, "evidence", "", "why it is met (required)")
				fs.StringVar(&commits, "commits", "", "the commit range the attestation cites (optional)")
			},
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return criteriaMet(e, pos[0], pos[1], evidence, commits)
			},
			Help: helpCriteriaMet,
		},
		{
			Name: "check", Arity: 1, EpicSlug: true, Usage: "criteria check SLUG [--json]",
			Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
				return criteriaCheck(e, pos[0])
			},
			Help: helpCriteriaCheck,
		},
		{
			Name: subEdit, Arity: pairArity, EpicSlug: true,
			Usage: "criteria edit SLUG SEQ --text|--criterion T [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.StringVar(&text, criterionName, "", "the replacement criterion (prefix '$ ' makes it runnable)")
				fs.StringVar(&criterion, criterionAlias, "",
					"the same flag as --text, under the corpus's historical spelling")
			},
			Run: func(e *cli.Env, pos []string, fs *flag.FlagSet) error {
				value, flagName, err := criterionFlag(fs, doorEdit, text, criterion)
				if err != nil {
					return err
				}
				return criteriaEdit(e, pos[0], pos[1], value, flagName)
			},
			Help: helpCriteriaEdit,
		},
	}}}
}

// criterionFlag resolves `criteria add`'s two spellings of ONE flag (§6.2,
// amendment `one-name-for-the-criterion-field`). `--criterion` is an
// accepted flag rather than a diagnosed typo because a diagnosis is not
// available here: the dispatcher parses flags in `parseFlags`
// (internal/cli/dispatch.go) and an unknown one dies in `fs.Parse` before
// any verb body runs, so the spelling an adopter learned from the import
// corpus can be given a meaning but never a message.
//
// `fs.Visit` — not the empty string — answers which were supplied: it walks
// only the flags actually set, so a `--text` given an empty value stays
// distinguishable from an absent `--text`, and the both-given refusal below
// fires on a real contradiction rather than on a default. It returns the
// resolved text and the flag name it arrived under, in that order.
//
// `criteria edit` resolves through the same helper (amendment
// `a-criterion-can-be-corrected`), so `door` names the invocation the
// refusal quotes: one resolution, one contradiction rule, two doors.
func criterionFlag(fs *flag.FlagSet, door, text, criterion string) (string, string, error) {
	var gotText, gotCriterion bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case criterionName:
			gotText = true
		case criterionAlias:
			gotCriterion = true
		}
	})
	switch {
	case gotText && gotCriterion:
		if text != criterion {
			return "", "", refuse("usage",
				"%s: --%s and --%s are one flag under two names, "+
					"and they were given different values; supply either one",
				door, criterionName, criterionAlias)
		}
		return text, "--" + criterionName, nil
	case gotCriterion:
		return criterion, "--" + criterionAlias, nil
	default:
		return text, "--" + criterionName, nil
	}
}

// criterionText screens a criterion's text for the gates EVERY criterion
// write door carries. It takes the door's own name and the flag name the
// value arrived under, so the §8.1 control-character refusal quotes the
// spelling the operator typed rather than the one the code prefers.
//
// It is shared rather than duplicated because `criteria edit` would
// otherwise be a BYPASS of gates `criteria add` holds (amendment
// `a-criterion-can-be-corrected`): a criterion no surface settles honestly
// could be written by editing a lawful one into that shape.
func criterionText(door, text, flagName string) error {
	if blankText(text) {
		// Names both spellings (§6.2): the reader who reached an empty
		// door from the corpus side is looking for `--criterion`, and a
		// refusal that mentions only `--text` sends them guessing a
		// third name.
		return refuse("usage",
			"%s requires --%s carrying text (or --%s, the same flag under the corpus's "+
				"historical spelling)", door, criterionName, criterionAlias)
	}
	if err := validateText(flagName, text); err != nil {
		return err
	}
	// §5.4's runnable form is `$ ` followed by A SHELL COMMAND. The bare
	// prefix — or the prefix and whitespace — names none, and once stored it
	// is a criterion no surface can settle honestly: `criteria met` refuses
	// it as runnable, while `criteria check` and close condition (3) execute
	// an empty command that trivially succeeds and record that as evidence
	// (task #119). The two write doors are the only places the shape is
	// refusable — `import`, `load` and raw SQL seat rows past them, and no
	// `verify` rule checks for this shape — so `criteria edit` is such a
	// row's repair, never its detection. The message names the shape rather
	// than the character count, because the caller's next move is to supply
	// the command, not to pad the text.
	if cmd, runnable := runnableCommand(text); runnable && strings.TrimSpace(cmd) == "" {
		return refuse("usage",
			"criterion %q is runnable but names no command: a runnable criterion is '$ '"+
				" followed by the command `criteria check` runs, and an owner-attested one"+
				" does not start with '$ '", bounded(text))
	}

	return nil
}

// criteriaAdd seats a new criterion at the epic's next free `seq`.
func criteriaAdd(e *cli.Env, slug, text, flagName string) error {
	if err := criterionText(doorAdd, text, flagName); err != nil {
		return err
	}
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		if err := refuseTerminalEpic(ctx, tx, slug, "criteria add"); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO epic_criteria (epic, seq, criterion)
			VALUES (?1, COALESCE((SELECT MAX(seq) FROM epic_criteria WHERE epic = ?1), 0) + 1, ?2)`,
			slug, text); err != nil {
			return nil, err //nolint:wrapcheck // FK and CHECK speak through the mapper
		}
		return []Event{{Entity: epicPrefix + slug, Event: evCriteria, Detail: "add: " + text}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{jsonEpicKey: slug, jsonActionKey: subAdd})
	}
	_, _ = fmt.Fprintf(e.Stdout, "criterion added to epic:%s\n", slug)
	return nil
}

// lookupCriterion reads one criterion's text, distinguishing a MISSING ROW
// from a driver failure (task #120). Only sql.ErrNoRows is the not-found
// refusal §6.1 classes as understood-and-denied at exit 1; a busy, corrupt or
// cancelled read denied nothing and established nothing about the row, so it
// rides out wrapped and reaches the mapper's environment/infrastructure tier
// at exit 2. A bare `err != nil` used to answer both with the refusal, which
// made that tier unreachable from this path and told the caller a criterion
// was absent on the evidence of a failed question.
func lookupCriterion(ctx context.Context, tx *sql.Tx, slug string, seq int64) (storedCriterion, error) {
	var row storedCriterion
	err := tx.QueryRowContext(ctx,
		`SELECT criterion, met, evidence FROM epic_criteria WHERE epic = ? AND seq = ?`,
		slug, seq).Scan(&row.criterion, &row.met, &row.evidence)
	if errors.Is(err, sql.ErrNoRows) {
		return storedCriterion{}, refuse("not-found", "no criterion %d on epic %q", seq, bounded(slug))
	}
	if err != nil {
		return storedCriterion{}, fmt.Errorf("read criterion %d on epic %q: %w", seq, slug, err)
	}

	return row, nil
}

// storedCriterion is one `epic_criteria` row as the verbs that READ before they
// write need it: the text `criteria met` classifies and `criteria edit`
// compares against, plus the acceptance state the edit destroys and must
// name in its event.
type storedCriterion struct {
	criterion string
	met       bool
	evidence  string
}

// clearedNote names what the edit's write DESTROYED, for the reader who
// arrives at the events trail later (§5.9). The reset itself is the verb's
// fixed semantics and needs no per-row restatement; which of the three
// states the row stood in before the write is a fact about the row, and
// nothing else records it — for a criterion seated by `import`, whose
// insert returns no event at all, this is the only record there will be.
//
// `met = 1` implies non-empty evidence (the §5.4 CHECK), so the three
// clauses are exhaustive and the met arm subsumes the evidence one.
func clearedNote(row storedCriterion) string {
	switch {
	case row.met:
		return " (was met; evidence cleared)"
	case row.evidence != "":
		return " (evidence cleared)"
	default:
		return ""
	}
}

// criteriaEdit rewrites one stored criterion in place and resets its
// acceptance state (amendment `a-criterion-can-be-corrected`). Before it,
// `epic_criteria` had no correction path of any kind: a misworded RUNNABLE
// criterion could not be attested (`criteria met` refuses a runnable one),
// could not be made to pass (`criteria check` re-runs the stored command),
// and blocked close condition (3) forever — the epic was permanently
// uncloseable and `epic dissolve` was the only terminal state left.
//
// `seq` is never reallocated: the criterion keeps the identity every
// blocker line, prior events row and owner's note already points at, and
// the dump's `(epic, seq)` ordering means an in-place rewrite moves nothing.
//
// `met` and `evidence` reset because an attestation attests a WORDING.
// Neither an owner's prose about the criterion as it then read nor a
// recorded PASS/FAIL line naming a command survives a change of the thing it
// is about; keeping `met = 1` across an edit would let an epic close on a
// criterion nobody attested and no command ever ran.
func criteriaEdit(e *cli.Env, slug, seqTok, text, flagName string) error {
	seq, err := strconv.ParseInt(seqTok, 10, 64)
	if err != nil {
		return refuse("usage", "%q is not a criterion seq", bounded(seqTok))
	}
	if err := criterionText(doorEdit, text, flagName); err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		if err := refuseTerminalEpic(ctx, tx, slug, doorEdit); err != nil {
			return nil, err
		}
		row, err := lookupCriterion(ctx, tx, slug, seq)
		if err != nil {
			return nil, err
		}
		// Refused BEFORE the UPDATE, and refused at all: an edit that
		// changes nothing would still blank `met` and `evidence`, destroying
		// a valid attestation for no benefit.
		if row.criterion == text {
			return nil, refuse("no-change", "criterion %d on epic %q already reads that", seq, bounded(slug))
		}
		// `commits` resets with the other two (amendment
		// `criteria-carry-their-commits`): a cited range attests the same
		// wording the evidence does.
		if _, err := tx.ExecContext(ctx,
			`UPDATE epic_criteria SET criterion = ?, met = 0, evidence = '', commits = '' WHERE epic = ? AND seq = ?`,
			text, slug, seq); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		// §5.9's old→new detail with BOTH operands bounded: the trail
		// carries pointers, not archives — the full new value is in the row
		// and every dump after this write, the full old value in the prior
		// committed dump where one exists.
		return []Event{{
			Entity: epicPrefix + slug, Event: evCriteria,
			Detail: fmt.Sprintf("edit %d%s: %s→%s",
				seq, clearedNote(row), bounded(row.criterion), bounded(text)),
		}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]any{
			jsonEpicKey: slug, "seq": seq, jsonActionKey: subEdit, metName: false,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "criterion %d edited; met and evidence cleared\n", seq)

	return nil
}

// screenMetFlags runs `criteria met`'s two text doors: `--evidence` is
// required and carries text, `--commits` is optional and shape-gated.
func screenMetFlags(evidence, commits string) error {
	if blankText(evidence) {
		return refuse("usage", "criteria met requires --evidence carrying text")
	}
	if err := validateText("--evidence", evidence); err != nil {
		return err
	}
	if err := validateText("--commits", commits); err != nil {
		return err
	}
	return checkCommitsShape(commits)
}

// criteriaMet is for owner-attested (non-runnable) criteria only —
// recorded prose is never presented as a machine-verified pass (§5.4).
//
// `--commits` is the attestation's optional provenance cell (amendment
// `criteria-carry-their-commits`): §5.7's three forms, gated by the same
// grammar-only check the worklog doors run, and never resolved here.
func criteriaMet(e *cli.Env, slug, seqTok, evidence, commits string) error {
	seq, err := strconv.ParseInt(seqTok, 10, 64)
	if err != nil {
		return refuse("usage", "%q is not a criterion seq", bounded(seqTok))
	}
	if err := screenMetFlags(evidence, commits); err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		if err := refuseTerminalEpic(ctx, tx, slug, "criteria met"); err != nil {
			return nil, err
		}
		row, err := lookupCriterion(ctx, tx, slug, seq)
		if err != nil {
			return nil, err
		}
		if _, runnable := runnableCommand(row.criterion); runnable {
			return nil, refuse("runnable", "criterion %d is runnable; `criteria check` is its only judge", seq)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE epic_criteria SET met = 1, evidence = ?, commits = ? WHERE epic = ? AND seq = ?`,
			evidence, commits, slug, seq); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		detail := fmt.Sprintf("met %d: %s", seq, evidence)
		if commits != "" {
			detail += "; commits: " + bounded(commits)
		}
		return []Event{{Entity: epicPrefix + slug, Event: evCriteria, Detail: detail}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]any{jsonEpicKey: slug, "seq": seq, metName: true})
	}
	_, _ = fmt.Fprintf(e.Stdout, "criterion %d met\n", seq)
	return nil
}

// reportCheck writes the check's own account: the per-criterion lines and
// then a summary — what executed, what passed, and how many owner-attested
// criteria were counted and left alone — or, on a terminal epic, the
// disclaimer that nothing was recorded. The summary is what an epic with no
// runnable criterion has to show for a run that still wrote an events row;
// its attested tally is information and never a verdict, because an
// attested criterion is close condition (3)'s to judge (§6.2). Under --json
// these are FIELDS of one document rather than printed lines, since a JSON
// answer is one value and nothing beside it (§6.1, task #108).
func reportCheck(e *cli.Env, slug string, output []string, counts checkCounts, reportOnly bool) error {
	if e.JSON {
		if output == nil {
			output = []string{} // an epic with no runnable criterion marshals [], never null
		}
		doc := map[string]any{jsonEpicKey: slug, "output": output, "report_only": reportOnly}
		if !reportOnly {
			doc["runnable_executed"] = counts.executed
			doc["runnable_passed"] = counts.passed
			doc["attested_not_judged"] = counts.attested
		}

		return printJSON(e, doc)
	}
	for _, l := range output {
		_, _ = fmt.Fprintln(e.Stdout, textrules.EscapeInvisible(l))
	}
	if reportOnly {
		_, _ = fmt.Fprintf(e.Stdout, "epic:%s is terminal: results reported, not recorded\n", slug)

		return nil
	}
	_, _ = fmt.Fprintf(e.Stdout,
		"epic:%s: %d runnable criterion(s) executed, %d passed; %d owner-attested criterion(s) counted, not judged\n",
		slug, counts.executed, counts.passed, counts.attested)

	return nil
}

// criteriaCheck executes the runnable criteria standalone; the same
// engine runs inside epic close's condition (3).
func criteriaCheck(e *cli.Env, slug string) error {
	var output []string
	var counts checkCounts
	var failed, reportOnly bool
	err := Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		// On a terminal epic the check still RUNS — "does this closed
		// epic's criterion still hold?" is a legitimate question — but
		// records nothing: persisting would overwrite the acceptance
		// record the epic was closed on, which no verb can restore
		// (amendment `terminal-epics-refuse-reopening-writes`).
		terminal, _, err := epicIsTerminal(ctx, tx, slug)
		if err != nil {
			return nil, err
		}
		reportOnly = terminal
		// Standalone check: only a failed RUNNABLE criterion is a
		// failure; unmet owner-attested criteria belong to the epic
		// close's condition (3), not to this verb (§6.2, task #7).
		_, failedRuns, out, cnt, err := runCriteria(ctx, tx, slug, !terminal)
		if err != nil {
			return nil, err
		}
		output = out
		counts = cnt
		failed = len(failedRuns) > 0
		if terminal {
			// "Records NOTHING" is the whole sentence: the criteria rows
			// are already spared by persist=false, and the events row —
			// with the dump, STATE.md and the sidecar its commit dragged
			// behind it — goes the same way, or the verb records while
			// printing that it did not (task #122).
			return nil, errReportOnly
		}
		return []Event{{
			Entity: epicPrefix + slug, Event: evCriteria,
			Detail: fmt.Sprintf("check: %d line(s), failed=%v", len(out), failed),
		}}, nil
	})
	if err != nil {
		return err
	}
	if err := reportCheck(e, slug, output, counts, reportOnly); err != nil {
		return err
	}
	if failed {
		return refuse("criteria", "a runnable criterion failed")
	}
	return nil
}
