package verb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/skipmarker"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// defaultTailLimit is how many records `telemetry tail` prints unasked. It
// is a screenful, and it is what bounds the read: the journal is never read
// whole, so the limit is what decides how many day files are opened at all.
const defaultTailLimit = 20

// TelemetryVerb returns §6.2's `telemetry` family: the reader's and the
// owner's door onto §6.1's invocation journal. None of its subs writes a
// tracker row or opens the database — `on`, `off` and `clear` write
// per-machine gitignored state and nothing else — so the family stays
// read-only in the sense §6.1's rule uses.
//
// Every sub refuses outside a tracker exactly as `gate skip-mark` does: the
// journal lives inside `.selftracked/`, so a directory without one has no
// journal to report on, and answering with an empty status would describe a
// tracker that is not there.
func TelemetryVerb() cli.Verb {
	var since, verbFilter string
	var limit int

	return cli.Verb{Name: nameTelemetry, Subs: []cli.Sub{
		{
			Name: "status", Arity: 0, Usage: "telemetry status [--json]", Help: helpTelemetryStatus,
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error { return telemetryStatus(e) },
		},
		{
			Name: "on", Arity: 0, Usage: "telemetry on [--json]", Help: helpTelemetryOn,
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error { return telemetrySwitch(e, true) },
		},
		{
			Name: stateOff, Arity: 0, Usage: "telemetry off [--json]", Help: helpTelemetryOff,
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error { return telemetrySwitch(e, false) },
		},
		{
			Name: subPath, Arity: 0, Usage: "telemetry path [--json]", Help: helpTelemetryPath,
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error { return telemetryPath(e) },
		},
		{
			Name: "clear", Arity: 0, Usage: "telemetry clear [--json]", Help: helpTelemetryClear,
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error { return telemetryClear(e) },
		},
		{
			Name: "tail", Arity: 0, Help: helpTelemetryTail,
			Usage: "telemetry tail [--since REF] [--verb V] [--limit N] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.StringVar(&since, "since", "", "only days at or after this RFC3339 timestamp or YYYY-MM-DD date")
				fs.StringVar(&verbFilter, "verb", "", "only records of this verb")
				fs.IntVar(&limit, "limit", defaultTailLimit, "how many records to print")
			},
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return telemetryTail(e, since, verbFilter, limit)
			},
		},
		{
			Name: subCorrelation, Arity: 1, Usage: "telemetry correlation on|off [--json]",
			Help: helpTelemetryCorrelation,
			Run:  func(e *cli.Env, pos []string, _ *flag.FlagSet) error { return telemetryCorrelation(e, pos[0]) },
		},
		{
			// §11.4's own handler: never typed by hand, so it declares its own
			// arity like every other sub, but its Usage names the settings
			// command that invokes it rather than a caller's own syntax. The
			// registry still adds --json to its FlagSet like every sub's, but
			// Usage omits "[--json]": §11.4 fixes the hook's own protocol
			// answer, so a caller-set --json has nothing to change.
			// NoJournal marks this invocation as §6.1's one named exception
			// (§11.4): journalling it too would double every correlated call.
			Name: subHook, Arity: 0, Usage: "telemetry hook", Help: helpTelemetryHook, NoJournal: true,
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error { return telemetryHook(e) },
		},
	}}
}

// nameTelemetry is the family's one spelling, named by the registration and
// by every refusal below. subPath is the same for the `path` sub, whose
// name is also the key its --json document answers under, and
// subCorrelation for §11.4's switch sub, whose name is also the status
// key and the action its --json documents answer with. stateOff is both
// the `off` sub and the correlation switch's off state; subHook is §11.4's
// handler.
const (
	nameTelemetry  = "telemetry"
	subPath        = "path"
	subCorrelation = "correlation"
	subHook        = "hook"
	stateOff       = "off"
)

// requireJournalHome is the family's shared refusal, `gate skip-mark`'s
// verbatim: the instance directory must exist, and the advice half walks
// like every other §6.1 resolution site rather than proposing an `init`
// that would create a nested tracker.
func requireJournalHome() error {
	if _, err := os.Stat(instanceDir); err != nil {
		return &cli.CodedError{
			Code:    codeNotFound,
			Message: instance.NotFoundMessage(instanceDir),
			Status:  refusal,
		}
	}

	return nil
}

// telemetryStatus reports the writer's state, including the one thing a
// broken writer cannot report about itself: whether the append it would
// make can be made. The probe is performed at the moment of asking (§6.2) —
// a cached or inferred answer is exactly the answer that is wrong when it
// matters.
func telemetryStatus(e *cli.Env) error {
	if err := requireJournalHome(); err != nil {
		return err
	}
	reason := telemetry.Disabled()
	enabled := reason == telemetry.ReasonNone
	writable := telemetry.Probe()
	capped := telemetry.Capped()
	correlation := telemetry.CorrelationStatus()
	corr := telemetry.TodayCorrelationSummary()
	observed := telemetry.ObserverCount()
	warn := traceCoverageLost(enabled, corr)
	if e.JSON {
		doc := map[string]any{
			"enabled": enabled, "disabled_by": reason, "writable": writable, "capped": capped,
			subPath: telemetry.Dir(), subCorrelation: correlation,
			"corr_today": corr.HasCorr, "claude_without_corr": corr.ClaudeWithoutCorr,
			"claude_total": corr.ClaudeTotal, "claude_without_trace": corr.ClaudeWithoutTrace,
			"permission_requests_correlated": observed,
		}
		if warn {
			doc["trace_warning"] = traceWarning
		}
		if observed > 0 {
			doc["remedy"] = observerRemedy
		}

		return printJSON(e, doc)
	}
	_, _ = fmt.Fprintf(e.Stdout,
		"enabled: %t\ndisabled_by: %s\nwritable: %t\ncapped: %t\npath: %s\n"+
			"correlation: %s\ncorr_today: %t\nclaude_without_corr: %d/%d\nclaude_without_trace: %d/%d\n",
		enabled, reason, writable, capped, telemetry.Dir(),
		correlation, corr.HasCorr, corr.ClaudeWithoutCorr, corr.ClaudeTotal,
		corr.ClaudeWithoutTrace, corr.ClaudeTotal)
	if warn {
		_, _ = fmt.Fprintf(e.Stdout, "trace_warning: %s\n", traceWarning)
	}
	_, _ = fmt.Fprintf(e.Stdout, "permission_requests_correlated: %d\n", observed)
	if observed > 0 {
		_, _ = fmt.Fprintf(e.Stdout, "remedy: %s\n", observerRemedy)
	}

	return nil
}

// traceCoverageLost is §6.2's warning condition: the journal is on, this
// process carries a valid trace context — the harness running it has
// tracing on — and yet none of today's `caller=claude` records carries one.
// A machine with the journal or tracing off never meets the first two
// halves, so it is never warned; a partial loss is the analysis's to find,
// not this line's. The `telemetry status` help Notes restate the four
// conjuncts, so a change here changes them there too.
func traceCoverageLost(enabled bool, s telemetry.CorrelationSummary) bool {
	return enabled && telemetry.TraceContextPresent() && s.ClaudeTotal > 0 && s.ClaudeWithoutTrace == s.ClaudeTotal
}

// traceWarning is the line §6.2 prints beside a lost trace context.
const traceWarning = "this call carries a trace context but none of today's caller=claude records does; " +
	"the binary on PATH may predate it, or the variable is cleared before strk runs"

// observerRemedy is §6.2's "the remedy beside a non-zero count": what the
// count measures — a PermissionRequest prompted by an exact allow rule that
// stopped matching once the hook rewrote the command (§11.4) — and the two
// ways to stop it growing, printed only when the count is not zero.
const observerRemedy = "telemetry clear resets the counter; a wildcard allow rule (Bash(strk *) or " +
	"Bash(strk <verb> *)) stops the prompts an exact rule now misses; turn the switch off at its own " +
	"source (STRK_CORRELATION, or telemetry correlation off for this repository's marker) to stop " +
	"correlating"

// telemetryCorrelation sets or removes §11.4's own marker (never
// STRK_CORRELATION, which this binary never sets), and on `on` prints the
// recipe the section names: what a rewritten call does to an exact versus a
// wildcard allow rule, and where to turn the switch off again.
func telemetryCorrelation(e *cli.Env, state string) error {
	if err := requireJournalHome(); err != nil {
		return err
	}
	switch state {
	case "on":
		if err := telemetry.TurnCorrelationOn(); err != nil {
			return fmt.Errorf("telemetry correlation on: %w", err)
		}
		if e.JSON {
			return printJSON(e, map[string]string{jsonActionKey: subCorrelation, nameState: "on", "recipe": correlationRecipe})
		}
		_, _ = fmt.Fprintln(e.Stdout, "correlation: on")
		// The recipe carries a literal %s (the quoted members); writing it
		// keeps go vet's printf check quiet, where Fprint would not.
		_, _ = io.WriteString(e.Stdout, correlationRecipe)

		return nil
	case stateOff:
		if err := telemetry.TurnCorrelationOff(); err != nil {
			return fmt.Errorf("telemetry correlation off: %w", err)
		}
		if e.JSON {
			return printJSON(e, map[string]string{jsonActionKey: subCorrelation, nameState: stateOff})
		}
		_, _ = fmt.Fprintln(e.Stdout, "correlation: off")

		return nil
	}

	return cli.Usage("telemetry correlation: %q is neither \"on\" nor \"off\"", state)
}

// correlationRecipe is §11.4's printed recipe (`telemetry correlation on`):
// what a rewritten call does to Claude Code's own permission rules, the
// build-match caveat, and how to turn the switch off again wherever it was
// turned on.
const correlationRecipe = "" +
	"An exact allow rule (e.g. Bash(strk list)) stops matching a rewritten\n" +
	"call and prompts, or refuses in print mode; Bash(strk *) and\n" +
	"Bash(strk <verb> *) keep matching. The hook's and the shell's strk must\n" +
	"be one build, or the flag is refused. Compound commands stay\n" +
	"uncorrelated. Deny and ask rules see the rewritten text, which shows in\n" +
	"prompts and denials. Keep one installed copy of the hook.\n" +
	"A repository that enables the plugin and also commits these two counts each\n" +
	"permission request twice: keep one or the other.\n" +
	"STRK_CORRELATION set in a shared project settings file's env only takes\n" +
	"effect once the folder is trusted.\n" +
	"Turn the switch off wherever it was turned on: STRK_CORRELATION=1 in\n" +
	"the environment it was exported for, or `telemetry correlation off` in\n" +
	"this repository if the marker was used here.\n" +
	"A repository without the plugin carries no correlation member until it\n" +
	"commits these two, exactly as the specification's section 11.4 quotes\n" +
	"them (amendment execution-paths-disclosed-and-correlation-members-on-demand):\n" +
	correlationMembers

// correlationMembers is §11.4's quoted object, the two members a plugin-free
// repository commits itself when it turns correlation on; the adoption
// skill's stage 7 offers exactly this text. Kept byte for byte with the
// specification's quote, which TestCorrelationRecipePrintsTheMembers reads.
const correlationMembers = "" +
	"{\"hooks\": {\"PreToolUse\": [{\"matcher\": \"Bash\", \"hooks\": [{\"type\": \"command\", \"if\": \"Bash(strk *)\"" +
	", \"timeout\": 5, \"command\": \"/bin/sh -c 'o=$(strk telemetry hook 2>/dev/null) && printf %s \\\"$o\\\"" +
	"; exit 0'\"}]}]," + "\n" +
	"  \"PermissionRequest\": [{\"matcher\": \"Bash\", \"hooks\": [{\"type\": \"command\", \"if\": \"Bash(strk *)\", " +
	"\"timeout\": 5, \"command\": \"/bin/sh -c 'case :$PATH: in *::*|*:[!/]*) exit 0;; esac; o=$(strk tele" +
	"metry hook 2>/dev/null) && printf %s \\\"$o\\\"; exit 0'\"}]}]}}" + "\n" +
	""

// telemetrySwitch sets the persisted switch. It states the state it leaves
// behind rather than what it changed: `telemetry off` twice is not an
// error, and a caller reading the second line wants the state, not the
// diff.
func telemetrySwitch(e *cli.Env, on bool) error {
	if err := requireJournalHome(); err != nil {
		return err
	}
	state, turn := telemetry.ReasonMarker, telemetry.TurnOff
	if on {
		state, turn = "on", telemetry.TurnOn
	}
	if err := turn(); err != nil {
		// Unclassified, so §6.1's mapper gives it the environment exit: a
		// switch that could not be written is a filesystem fact, never a
		// caller's mistake.
		return fmt.Errorf("telemetry %s: %w", state, err)
	}
	if e.JSON {
		return printJSON(e, map[string]any{jsonActionKey: state, "enabled": on})
	}
	_, _ = fmt.Fprintf(e.Stdout, "telemetry: %s\n", state)

	return nil
}

// telemetryPath prints the journal directory, relative — §14 keeps an
// absolute path off this surface as firmly as it keeps one out of a record.
func telemetryPath(e *cli.Env) error {
	if err := requireJournalHome(); err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{subPath: telemetry.Dir()})
	}
	_, _ = fmt.Fprintln(e.Stdout, telemetry.Dir())

	return nil
}

// telemetryClear deletes the journal's data AFTER naming it (§6.2): the
// owner's own records are being destroyed, and a delete that printed only a
// count would leave nobody able to say what was lost. The off marker and
// the directory itself stay — a clear that silently re-enabled the writer
// would be the worst kind of surprise.
func telemetryClear(e *cli.Env) error {
	if err := requireJournalHome(); err != nil {
		return err
	}
	var deleted []string
	// The listing and its deletes are ONE critical section: a close running
	// between them would rename a listed day file into a claim, and the next
	// close would merge that claim into a fresh archive — records this
	// command reported as deleted would come back.
	// The close lock is one of the listed files but not one of the deleted:
	// the lock guards only while its name exists, and UnderCloseLock unlinks
	// it itself once the deletes are done. Naming it here would also report
	// as destroyed a file this very command may have created.
	err := telemetry.UnderCloseLock(func() error {
		files, err := telemetry.DataFiles()
		if err != nil {
			return fmt.Errorf("list: %w", err)
		}
		deleted = make([]string, 0, len(files))
		for _, f := range withoutCloseLock(files) {
			if !e.JSON {
				_, _ = fmt.Fprintln(e.Stdout, f)
			}
			if err := telemetry.Remove(f); err != nil {
				return fmt.Errorf("delete: %w", err)
			}
			deleted = append(deleted, f)
		}

		return nil
	})
	if err != nil {
		// A close held the lock for every try: classified, so the mapper gives
		// it a named code instead of the unclassified error class.
		if errors.Is(err, telemetry.ErrCloseInProgress) {
			return &cli.CodedError{
				Code:    "busy",
				Message: "telemetry clear: " + err.Error(),
				Status:  infra,
			}
		}

		return fmt.Errorf("telemetry clear: %w", err)
	}
	if e.JSON {
		return printJSON(e, map[string]any{jsonActionKey: "clear", "deleted": deleted})
	}

	return nil
}

// withoutCloseLock drops the close lock from DataFiles' listing: it is the
// one entry telemetryClear runs under rather than deletes.
func withoutCloseLock(files []string) []string {
	rest := make([]string, 0, len(files))
	for _, f := range files {
		if filepath.Base(f) != telemetry.CloseLockName {
			rest = append(rest, f)
		}
	}

	return rest
}

// telemetryTail prints recent records as the raw JSON lines they are
// stored as, oldest first. Re-rendering them would put a second contract on
// a shape §6.1 already fixes, and the reader of this output is a program.
func telemetryTail(e *cli.Env, since, verbFilter string, limit int) error {
	if err := requireJournalHome(); err != nil {
		return err
	}
	if limit < 1 {
		return cli.Usage("telemetry tail: --limit takes a positive count, got %d", limit)
	}
	res, err := telemetry.Tail(telemetry.TailOptions{Since: since, Verb: verbFilter, Limit: limit})
	if err != nil {
		if errors.Is(err, telemetry.ErrSinceFormat) {
			return cli.Usage("telemetry tail: %v", err)
		}

		return fmt.Errorf("telemetry tail: %w", err)
	}
	// A damaged file is named on stderr, one line each, and the exit stays
	// 0: the records before the damage are the answer (§6.2).
	for _, path := range res.Damaged {
		_, _ = fmt.Fprintln(e.Stderr, "telemetry tail: skipped undecodable data in "+path)
	}
	lines := res.Lines
	e.Rows = len(lines)
	if e.JSON {
		return printJSON(e, map[string]any{"records": rawRecords(lines)})
	}
	for _, line := range lines {
		_, _ = fmt.Fprintln(e.Stdout, line)
	}

	return nil
}

// rawRecords hands the stored lines to the one §6.1 encoder unchanged. A
// line that is not valid JSON — a torn append, a hand-edited file — is
// dropped rather than sinking the whole document: the reader asked for the
// records that are there.
func rawRecords(lines []string) []json.RawMessage {
	out := make([]json.RawMessage, 0, len(lines))
	for _, line := range lines {
		if json.Valid([]byte(line)) {
			out = append(out, json.RawMessage(line))
		}
	}

	return out
}

// publishSnapshot fills §6.1's `state` group from the connection the verb
// already holds — never a second connection, and never the divergence check
// or the git-shelling staleness scan, which `prime` alone records. Every
// failure is swallowed: the snapshot is a description of the invocation,
// and a description that cannot be taken must not change what the
// invocation did.
func publishSnapshot(ctx context.Context, db *sql.DB) {
	var s telemetry.StateSnapshot
	err := db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM v_ready),
		(SELECT COUNT(*) FROM tasks WHERE status = ? AND parked = ''),
		(SELECT COUNT(*) FROM tasks WHERE status = ?),
		(SELECT COUNT(*) FROM tasks WHERE parked <> '')`,
		statusTriage, statusInReview).Scan(&s.Ready, &s.Triage, &s.InReview, &s.Parked)
	if err != nil {
		return
	}
	if err := db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&s.SchemaVersion); err != nil {
		return
	}
	s.ActiveEpics = activeEpicSlugs(ctx, db)
	if st, err := os.Stat(filepath.Join(instanceDir, dbFile)); err == nil {
		s.DBSize = st.Size()
	}
	telemetry.PublishState(&s)
}

// activeEpicSlugs is the snapshot's one list: which epics were live when
// this invocation ran. Empty on any failure, for the reason above.
func activeEpicSlugs(ctx context.Context, db *sql.DB) []string {
	rows, err := db.QueryContext(ctx, `SELECT slug FROM epics WHERE status = ? ORDER BY slug`, epicActive)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil
		}
		out = append(out, slug)
	}
	if err := rows.Err(); err != nil {
		return nil
	}

	return out
}

// publishCommitted tells §6.1's journal what a committed transaction wrote:
// `wrote_row` whenever it committed an events row — an events row is itself
// a tracker row, and every mutation appends one — and the touched entities,
// typed, from those rows. The ids are already in §4 spelling there; the type
// is read off that spelling and the event name (touchedOf). Duplicates are
// collapsed: a verb writing two events about one task touched one task.
func publishCommitted(events []Event) {
	if len(events) > 0 {
		telemetry.PublishWroteRow()
	}
	seen := map[telemetry.TouchedID]bool{}
	ids := make([]telemetry.TouchedID, 0, len(events))
	for _, ev := range events {
		id, ok := touchedOf(ev)
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		telemetry.PublishTouched(ids)
	}
}

// touchedOf types one events row's entity from §6.1's closed vocabulary.
// Every producer's spelling is distinct by construction: a task is `#N`, an
// epic `epic:SLUG` and a story `epic:SLUG/SID` (§4); a configuration key is
// unprefixed but is the entity of the `config` event alone; an artifact is
// its own `class[@scope]:relpath` token and is the entity of an `archive` or
// an `unarchive` event alone (`link archive|unarchive`); a path-dictionary
// token is unprefixed and is the entity of a `paths` or an `import` event.
// An entity with no type in the vocabulary is not listed.
func touchedOf(ev Event) (telemetry.TouchedID, bool) {
	id := ev.Entity
	switch {
	case notAnEntity(id):
		return telemetry.TouchedID{}, false
	case ev.Event == evConfig:
		return telemetry.TouchedID{T: telemetry.TouchConfig, ID: id}, true
	case ev.Event == evArchive || ev.Event == evUnarchive:
		return telemetry.TouchedID{T: telemetry.TouchArtifact, ID: id}, true
	case strings.HasPrefix(id, taskIDPrefix):
		return telemetry.TouchedID{T: telemetry.TouchTask, ID: id}, true
	case strings.HasPrefix(id, epicPrefix):
		if strings.Contains(id[len(epicPrefix):], "/") {
			return telemetry.TouchedID{T: telemetry.TouchStory, ID: id}, true
		}

		return telemetry.TouchedID{T: telemetry.TouchEpic, ID: id}, true
	case ev.Event == evPaths || ev.Event == evImport:
		return telemetry.TouchedID{T: telemetry.TouchPath, ID: id}, true
	}

	return telemetry.TouchedID{}, false
}

// notAnEntity names the events-row entities `touched` never lists: an
// empty one, the pending gate-skip marker — a file flag, not an entity
// (§6.1) — and a corpus fingerprint, a naming convention in the trail with
// no type in the vocabulary.
func notAnEntity(id string) bool {
	return id == "" || id == skipmarker.Entity || strings.HasPrefix(id, corpusEntityPrefix)
}
