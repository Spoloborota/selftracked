package verb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// screenImportStatus is the status pre-check the four status-carrying INSERT
// sites share (task #28, amendment
// `three-doors-compose-the-refusal-the-driver-used-to-print`). Each column's
// enum CHECK used to speak for the corpus here, echoing the whole enum and
// naming NO row — not the index, not the title, not even which of tasks,
// epics and stories carried it. The CHECKs all stay as the backstop that
// binds every writer, including §8.5's `load` door.
//
// The locator is the caller's, so the index it prints is the corpus's own
// 1-based position and not the loop's. The offending value rides `%q` and
// `bounded` on refuseIdentifier's reasoning: `%q` escapes bidi and format
// runes so a hostile status cannot re-render the message, and `bounded`
// stops the line from echoing an arbitrary payload at the agent reading it.
// The vocabulary is printed from the slice the schema is tied to, so the
// refusal cannot advertise a domain the column does not hold.
//
// The code is `constraint` and not `usage`: this is §6.1's constraint class,
// and task #28's own definition of done keeps the token where it is.
func screenImportStatus(where, what, status string, vocabulary []string) error {
	if slices.Contains(vocabulary, status) {
		return nil
	}

	return refuseConstraint("%s: status %q is not %s status; the corpus takes one of: %s",
		where, bounded(status), what, strings.Join(vocabulary, ", "))
}

// taskTerminal / epicTerminal / storyTerminal are the statuses that need
// --legacy to INSERT (INV-442/259): historical records carry them, ordinary
// new records do not.
var (
	taskTerminal  = map[string]bool{statusDone: true, statusWontDo: true, statusDuplicate: true}
	epicTerminal  = map[string]bool{epicClosed: true, epicDissolved: true}
	storyTerminal = map[string]bool{storyDone: true, storyDissolved: true}
)

// validate runs the pre-write checks that do not depend on git: text
// hygiene (§8.1) on every stored string, §4's identifier grammar on every
// slug and story id, and — without --legacy — the terminal-state refusal.
// The other two relaxations (synthesized dates, legacy: commits) are gated
// inside date resolution; all three answer to the single legacy bool
// (INV-439). Identifier shape is NOT among them: the migration guide §5
// lists exactly three relaxations and shape is not one, so the grammar check
// sits above the legacy branch and runs on both paths.
func (c *corpus) validate(legacy bool) error {
	// First, because every later reader of a criterion calls `text()`, which
	// picks one of the two spellings — and picking is only defensible once a
	// row carrying both with different values has been refused.
	if err := c.validateCriteriaSpelling(); err != nil {
		return err
	}
	if err := c.validateCriterionText(); err != nil {
		return err
	}
	if err := c.validateText(); err != nil {
		return err
	}
	if err := c.validateIdentifiers(); err != nil {
		return err
	}
	if err := c.validateFutureIncrement(); err != nil {
		return err
	}
	if legacy {
		return nil
	}
	return c.validateTerminal()
}

// validateCriteriaSpelling refuses a criterion row carrying BOTH accepted
// spellings of its text with different values (§6.2). The two names are one
// field, so two different values are two claims about it and no rule picks
// between them; identical values are redundant, not contradictory, and pass.
// It sits above the --legacy branch: the relaxations are three named
// historical ones (guide §5), and a corpus contradicting itself is not
// history, it is an authoring mistake in the file being written now.
//
// The slug rides `%q` and `bounded` on `refuseIdentifier`'s reasoning. This
// site needs it most: `validate` calls it FIRST, so the slug it echoes has
// not yet met §8.1's control-char gate, let alone the §4 shape check.
func (c *corpus) validateCriteriaSpelling() error {
	for _, e := range c.Epics {
		for i, cr := range e.Criteria {
			if cr.Text == nil || cr.Criterion == nil || *cr.Text == *cr.Criterion {
				continue
			}
			return refuse("usage",
				"epic %q criterion %d carries both %q and %q with different values; "+
					"they are one field under two names, so supply either one",
				bounded(e.Slug), i+1, criterionName, criterionAlias)
		}
	}
	return nil
}

// validateCriterionText refuses a criteria row that carries no criterion
// text at all: neither key, either key present as `null`, a key present
// and empty, or a key present and WHITESPACE-ONLY (amendment
// `a-given-flag-carries-text`, which widened the test from bare emptiness
// so the corpus and `criteria add` hold one field to one rule). The first
// four shapes resolve to the empty string through
// `criterionRow.text()`, and the schema's non-empty CHECK on
// `epic_criteria.criterion` would refuse them at the INSERT — as a
// `constraint` refusal quoting SQLite, which names neither the row in the
// corpus nor either accepted spelling. The fifth shape has no backstop at
// all: whitespace is non-empty by `len()`, so it satisfies that CHECK and
// lands as an open acceptance criterion that says nothing, which `epic
// close` still counts and `criteria met` can still attest.
//
// The verb door already refuses the identical defect cleanly (`criteria add
// requires --text (or --criterion …)`, a `usage` refusal). The two doors
// state one field's rules, so the corpus door refuses it in the same class,
// before the transaction, and names where in the corpus it sits — the same
// `epics[] row N` locating the identifier refusals use.
func (c *corpus) validateCriterionText() error {
	for ei, e := range c.Epics {
		for i, cr := range e.Criteria {
			if !blankText(cr.text()) {
				continue
			}
			return refuse("usage",
				"epics[] row %d (epic %q) criteria[] row %d carries no criterion text; "+
					"supply %q, or %q, the corpus's historical spelling",
				ei+1, bounded(e.Slug), i+1, criterionName, criterionAlias)
		}
	}
	return nil
}

// validateFutureIncrement requires a future_increment task to name the epic it
// is homed to, so the field gates a real check rather than sitting inert
// (INV-448).
//
// The title rides `%q` and `bounded` for the reason `refuseIdentifier` states
// below: every corpus-supplied value this file echoes is bounded, and a title
// is gated only by §8.1's control-char check, so arbitrary printable prose of
// any length would otherwise reach the refusal verbatim.
func (c *corpus) validateFutureIncrement() error {
	for _, t := range c.Tasks {
		if t.FutureIncrement && t.Epic == "" {
			return refuse("usage", "task %q is a future_increment but names no epic", bounded(t.Title))
		}
	}
	return nil
}

// The §4 identifier shapes the import door checks. An epic slug reuses
// `slugOK`, the very predicate `epic create` gates the front door with — its
// grammar and its bound both; a story id reuses `textrules.StoryNum`, so the
// ceiling `story add` refuses at is the ceiling a corpus meets too; a worklog
// row may reference `V-<number>` instead — a post-close validation row, not a
// story. None of this can live in the schema as it stands: `epics.slug`
// carries no shape CHECK at all, and `stories.id`'s `GLOB 'S[0-9]*'` admits
// anything after the first digit (`S1a`, `S1.5`, `S1-x`). §1.1 puts exactly
// this at the verb layer — schema teeth stop accidents, the verbs state the
// grammar.
var vRowShape = regexp.MustCompile(`^V-[0-9]+$`)

const (
	slugRule = `kebab-case: lowercase letters and digits joined by single dashes, ` +
		`1-64 runes, as in "token-rotation"`
	storyIDRule  = `S<number> inside the int64 ceiling, as in "S12"`
	storyRefRule = `S<number> inside the int64 ceiling, or V-<number> for a post-close ` +
		`validation row, as in "S12" or "V-1"`
)

// validateIdentifiers enforces §4's grammar on every identifier the corpus
// introduces — the ones it DECLARES in epics[] and stories[], and the ones it
// merely REFERENCES from a story, a task or a worklog row. References count
// because they reach the same columns: `insertExplicitStories` writes the
// story's epic, `materializeStories` writes a whole story row for a
// worklog-referenced id, and a task's epic lands in `tasks.epic`.
//
// It refuses rather than normalizes. Silently kebab-casing an adopter's
// identifier would rewrite their data, and the refusal names the offending
// value and the rule so the corpus gets fixed instead of guessed at.
func (c *corpus) validateIdentifiers() error {
	for i, e := range c.Epics {
		if err := checkEpicSlug(fmt.Sprintf("epics[] row %d", i+1), e.Slug); err != nil {
			return err
		}
	}
	for i, s := range c.Stories {
		where := fmt.Sprintf("stories[] row %d", i+1)
		if err := checkEpicSlug(where, s.Epic); err != nil {
			return err
		}
		if _, ok := textrules.StoryNum(s.ID); !ok {
			return refuseIdentifier(where, "story id", s.ID, storyIDRule)
		}
	}
	for i, t := range c.Tasks {
		if t.Epic == "" {
			continue // a task with no home names no slug
		}
		// The row INDEX locates the row; the title only helps the reader
		// recognise it. Titles are not unique — two malformed rows sharing one
		// would otherwise produce the same location twice.
		where := fmt.Sprintf("tasks[] row %d (task %q)", i+1, bounded(t.Title))
		if err := checkEpicSlug(where, t.Epic); err != nil {
			return err
		}
	}
	return c.validateWorklogIdentifiers()
}

// validateWorklogIdentifiers is the reference-only path: a corpus carrying
// nothing but worklog rows still reaches `epics.slug` and `stories.id`
// through them.
func (c *corpus) validateWorklogIdentifiers() error {
	for i, w := range c.Worklog {
		where := fmt.Sprintf("worklog[] row %d", i+1)
		if err := checkEpicSlug(where, w.Epic); err != nil {
			return err
		}
		if _, ok := textrules.StoryNum(w.Story); !ok && !vRowShape.MatchString(w.Story) {
			return refuseIdentifier(where, "story reference", w.Story, storyRefRule)
		}
	}
	return c.validatePathIdentifiers()
}

// validatePathIdentifiers applies §4's bounds to the `paths[]` token columns.
// The root travels `boundRoot` at insert time — the door `paths set` shares —
// but class and scope reach `path_dictionary` from this corpus with no shape
// or length rule of their own, so this is where their bound lives.
func (c *corpus) validatePathIdentifiers() error {
	for i, p := range c.Paths {
		where := fmt.Sprintf("paths[] row %d", i+1)
		for _, f := range []struct {
			what  string
			value string
			max   int
		}{
			{fieldClass, p.Class, textrules.ClassMax},
			{fieldScope, p.Scope, textrules.ScopeMax},
		} {
			if !textrules.InBounds(f.value, f.max) {
				return refuse("usage", "%s: %s %q is %d runes; §4 bounds it to %d",
					where, f.what, bounded(f.value), textrules.RuneLen(f.value), f.max)
			}
		}
	}
	return nil
}

func checkEpicSlug(where, slug string) error {
	if slugOK(slug) {
		return nil
	}
	return refuseIdentifier(where, "epic slug", slug, slugRule)
}

// refuseIdentifier is the shape all three grammar refusals share: where it
// was found, what it is, the offending value, the rule it broke.
//
// The value is BOUNDED and then rides %q. Both halves are load-bearing and
// neither replaces the other: %q escapes bidi and format runes so a hostile
// identifier cannot re-render the message, and `bounded` — the same 40-byte
// cut the events trail uses for the same reason — stops the message from
// echoing an arbitrary payload into the context of the agent that reads the
// refusal. §6 of the migration guide has an operator rehearsing imports and
// reading exactly these lines, so a corpus author has a channel here whether
// or not the import commits. The row index carries the location, so the
// value only has to be recognisable, not complete.
func refuseIdentifier(where, what, value, rule string) error {
	return refuse("usage",
		"%s: %s %q is not %s; fix the corpus — import refuses an identifier rather than rewriting it",
		where, what, bounded(value), rule)
}

// validateTerminal is the without-legacy relaxation gate: a terminal epic,
// task or story is a historical record only --legacy admits.
//
// Each identifying value rides `%q` and `bounded`, on `refuseIdentifier`'s
// reasoning below. The status is neither: it is one of the closed sets at
// the head of this file, so it carries nothing the corpus chose.
func (c *corpus) validateTerminal() error {
	for _, e := range c.Epics {
		if epicTerminal[e.Status] {
			return refuse("legacy-required", "epic %q is terminal (%s); a terminal INSERT needs --legacy",
				bounded(e.Slug), e.Status)
		}
	}
	for _, t := range c.Tasks {
		if taskTerminal[t.Status] {
			return refuse("legacy-required", "task %q is terminal (%s); a terminal INSERT needs --legacy",
				bounded(t.Title), t.Status)
		}
	}
	for _, s := range c.Stories {
		if storyTerminal[s.Status] {
			return refuse("legacy-required", "story %q/%q is terminal (%s); a terminal INSERT needs --legacy",
				bounded(s.Epic), bounded(s.ID), s.Status)
		}
	}
	return nil
}

// validateText passes every user-supplied string through §8.1's control-char
// gate, so a corpus can never smuggle a byte that breaks the one-line dump
// grammar.
func (c *corpus) validateText() error {
	for _, p := range c.Paths {
		if err := validateAll("path", p.Class, p.Scope, p.Root, p.Note); err != nil {
			return err
		}
	}
	if err := c.validateEpicsText(); err != nil {
		return err
	}
	for _, s := range c.Stories {
		if err := validateAll("story", s.Epic, s.ID, s.Title, s.Status, s.Dod); err != nil {
			return err
		}
	}
	for _, t := range c.Tasks {
		if err := validateAll("task", t.Title, t.Status, t.Note, t.Epic, t.PointerNote, t.OwnerSteer); err != nil {
			return err
		}
	}
	return c.validateWorklogText()
}

// validateEpicsText gates each epic's strings and — the A2 fix — its criteria
// (criterion/evidence), matching the sibling `criteria add`/`criteria met`.
func (c *corpus) validateEpicsText() error {
	for _, e := range c.Epics {
		if err := validateAll("epic", e.Slug, e.Goal, e.Status, e.StatusNote, e.CloseSweep); err != nil {
			return err
		}
		for _, cr := range e.Criteria {
			if err := validateAll("criterion", cr.text(), cr.Evidence); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *corpus) validateWorklogText() error {
	for _, w := range c.Worklog {
		if err := validateAll("worklog",
			w.Epic, w.Story, w.State, w.Commits, w.Gate, w.Review, w.Note, w.LegacyReason); err != nil {
			return err
		}
		for _, inc := range w.Increments {
			if err := validateAll("increment", inc.Commits, inc.Gate, inc.Note); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateAll(field string, values ...string) error {
	for _, v := range values {
		if err := validateText(field, v); err != nil {
			return err
		}
	}
	return nil
}

// insert is the mutate closure: it runs every INSERT in the one Write
// transaction (so the contiguity trigger, terminal-INSERT allowance and the
// CHECKs bind exactly as for a live write) and returns the events rows — one
// per imported task (the terminal ones R12 requires, plus the INV-056/440
// backfill marks), one per story it writes and one per path-dictionary row it
// writes (amendment `import-events-cover-stories-and-paths`, task #238), one
// per epic that is terminal, received worklog rows or received terminal story
// rows, the worklogged ones carrying the date-source map (INV-264/265/447).
//
// A JSON task row's `links[]`/`artifacts[]` are validated and written between
// insertTasks and insertWorklog (amendment
// `corpus-tasks-carry-links-and-artifacts`, task #242) — after every task in
// the batch has an assigned id, since a same-batch `tasks[N]` target resolves
// against one. That pass mints NO events row of its own.
func (im *importer) insert(ctx context.Context, tx *sql.Tx,
	c corpus, episodes []resolvedEpisode, tasks []resolvedTask,
) ([]Event, error) {
	corpusEvent, err := im.guardRepeatCorpus(ctx, tx)
	if err != nil {
		return nil, err
	}
	pathEvents, err := im.insertPaths(ctx, tx, c.Paths)
	if err != nil {
		return nil, err
	}
	if err := im.insertEpics(ctx, tx, c.Epics, earliestWorklog(episodes)); err != nil {
		return nil, err
	}
	storyEvents, err := im.insertStories(ctx, tx, c.Stories, episodes)
	if err != nil {
		return nil, err
	}
	taskEvents, taskIDs, err := im.insertTasks(ctx, tx, tasks)
	if err != nil {
		return nil, err
	}
	if err := insertTaskLinksAndArtifacts(ctx, tx, c.Tasks, taskIDs); err != nil {
		return nil, err
	}
	sourceMap, err := im.insertWorklog(ctx, tx, episodes)
	if err != nil {
		return nil, err
	}
	// The fingerprint row is PREPENDED: it records the corpus the same
	// transaction just wrote, ahead of the per-entity import rows. The order
	// is fixed and corpus-independent (amendment
	// `import-events-cover-stories-and-paths`): fingerprint, then every
	// entity-level row — tasks, then the sorted story rows, then the sorted
	// path rows — and last the epic aggregate, the one row that folds worklog
	// provenance in. It is a documentation-and-code convention, not a rule
	// any `verify` check reads.
	events := append([]Event{corpusEvent}, taskEvents...)
	events = append(events, storyEvents...)
	events = append(events, pathEvents...)
	return append(events, epicEvents(c.Epics, c.Stories, sourceMap)...), nil
}

// guardRepeatCorpus is the first statement of the insert path (§6.2, §10.1;
// amendment import-tasks-refuse-a-repeat-corpus). A corpus whose fingerprint
// already carries an `import` events row was imported into this instance
// before, and the whole batch is refused before any row is written — the
// `worklog-exists` shape exactly, and for the same reason: a task row has no
// natural key and no uniqueness constraint, so a corpus run twice inserted
// every task it declared a second time at exit 0.
//
// It returns the events row that records THIS corpus. Check and record share
// the import's own transaction, so a refused corpus records nothing and a
// committed one is recorded exactly once. The lookup is an equality on the
// indexed `events.entity` (§5.9), qualified by the event name because the
// prefix is a naming convention in a shared column and not a table of its own.
func (im *importer) guardRepeatCorpus(ctx context.Context, tx *sql.Tx) (Event, error) {
	entity := corpusEntityPrefix + im.fingerprint
	var at string
	err := tx.QueryRowContext(ctx,
		`SELECT at FROM events WHERE entity = ? AND event = ?`, entity, evImport).Scan(&at)
	switch {
	case err == nil:
		// The base name rides `bounded` on the rule every corpus-supplied
		// value in a refusal message rides (§11.1); `at` is a stored canonical
		// timestamp and is quoted whole.
		return Event{}, refuse("corpus-already-imported",
			"corpus %s was already imported at %s; importing it again would insert "+
				"every task it declares a second time", bounded(im.corpusName), at)
	case errors.Is(err, sql.ErrNoRows):
	default:
		return Event{}, fmt.Errorf("corpus fingerprint: %w", err)
	}
	return Event{
		Entity: entity,
		Event:  evImport,
		Detail: fmt.Sprintf("%s corpus %s", im.corpusFormat, bounded(im.corpusName)),
	}, nil
}

// insertPaths writes the corpus paths[] and returns one `import` events row
// per row it wrote (amendment `import-events-cover-stories-and-paths`, §6.2,
// §10.1; task #238). Before it, this door had no `Event` return path at all,
// while live `paths set`/`move` write one events row over the identical
// `path_dictionary` row — the one clean asymmetry the import-coverage survey
// found. The entity is the row's own `dictToken`, the token those live verbs
// already address; the detail adapts `setDetail`'s "set TOKEN -> ROOT" shape
// for a first set, there being no superseded root to name (a collision is
// `path-exists` above, so import never overwrites one). §7's R8 carries the
// matching exemption: a `dictToken` carries no colon and is not a §4
// reference, and the `paths`/`config`/`gate-skip` skip is keyed on the event
// name, which an `import` row does not share.
func (im *importer) insertPaths(ctx context.Context, tx *sql.Tx, paths []pathRow) ([]Event, error) {
	var events []Event
	for _, p := range paths {
		// A (class, scope) already in the dictionary is a clean refusal, not a
		// raw UNIQUE driver string (RC-3). Both halves ride `%q` and `bounded`
		// on `refuseIdentifier`'s reasoning: neither column carries a shape or
		// a length rule, so a corpus chooses them freely.
		exists, err := pathExists(ctx, tx, p.Class, p.Scope)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, refuse("path-exists", "path (%q, %q) already exists in the instance",
				bounded(p.Class), bounded(p.Scope))
		}
		// The import door writes the same column `paths set` does, so it
		// runs the same validation (amendment
		// `path-roots-are-bounded-to-the-repository`): before it, this
		// INSERT took the corpus value uncleaned and unchecked, which made
		// a corpus the one route by which an absolute or escaping root
		// entered the dictionary.
		root, err := boundRoot(p.Root)
		if err != nil {
			return nil, err
		}
		eph := int64(0)
		if p.Ephemeral {
			eph = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES (?, ?, ?, ?, ?)`,
			p.Class, p.Scope, root, eph, p.Note); err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		token := dictToken(p.Class, p.Scope)
		events = append(events, Event{
			Entity: token, Event: evImport,
			Detail: fmt.Sprintf("import %s -> %s", token, root),
		})
	}
	// Sorted by the row's own token, so the trail's order is the dictionary's
	// and not the corpus author's.
	slices.SortFunc(events, func(a, b Event) int { return strings.Compare(a.Entity, b.Entity) })
	return events, nil
}

// pathExists reports whether the instance already holds a (class, scope) path.
func pathExists(ctx context.Context, tx *sql.Tx, class, scope string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM path_dictionary WHERE class = ? AND scope = ?`, class, scope).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("path lookup: %w", err)
	}
	return true, nil
}

// epicLocator is the corpus locator every epics-section refusal is composed
// from — the row's 1-based position in the corpus's own section and its
// bounded slug. It is one function and not three copies because the three
// producers (the status pre-check, the created_at bound and the close_sweep
// resolver) must locate the same row with the same bytes.
func epicLocator(i int, slug string) string {
	return fmt.Sprintf("epics[] row %d (epic %q)", i+1, bounded(slug))
}

func (im *importer) insertEpics(ctx context.Context, tx *sql.Tx, epics []epicRow, earliest map[string]string) error {
	for i, e := range epics {
		// An epic slug already in the DB is a clean refusal, not a raw UNIQUE
		// driver string (RC-3). The slug is `bounded` on `refuseIdentifier`'s
		// reasoning: §4's 64-rune bound is far past the 40 a message quotes.
		exists, err := epicExists(ctx, tx, e.Slug)
		if err != nil {
			return err
		}
		if exists {
			return refuse("epic-exists", "epic %q already exists in the instance", bounded(e.Slug))
		}
		status := e.Status
		if status == "" {
			status = epicBacklog
		}
		where := epicLocator(i, e.Slug)
		if err := screenImportStatus(where, "an epic", status, epicStatusVocabulary); err != nil {
			return err
		}
		// The corpus close_sweep is resolved HERE, at the top of the loop
		// body and unconditionally, not inside sweepAnchor: that branch is
		// reached only when the corpus supplied no explicit created_at
		// (epicCreatedAt returns first otherwise), so a row carrying both
		// fields would reach the INSERT with its close_sweep never parsed.
		sweep, err := im.resolveCloseSweep(e, where)
		if err != nil {
			return err
		}
		created, err := im.epicCreatedAt(i, e, sweep, earliest)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO epics (slug, goal, status, status_note, close_sweep, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			e.Slug, e.Goal, status, e.StatusNote, sweep.day, created); err != nil {
			return err //nolint:wrapcheck // the epic CHECKs speak through the mapper
		}
		if err := im.insertCriteria(ctx, tx, e, where); err != nil {
			return err
		}
	}
	return nil
}

// epicExists reports whether the instance already holds an epic with this slug.
func epicExists(ctx context.Context, tx *sql.Tx, slug string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM epics WHERE slug = ?`, slug).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("epic lookup: %w", err)
	}
	return true, nil
}

// epicCreatedAt derives a deterministic epics.created_at (A6/RC-2): an
// explicit corpus field wins; else the EARLIEST available anchor — the min of
// the epic's earliest imported worklog date and (for a CLOSED epic) its
// close_sweep — so created_at never postdates close_sweep; else — an epic with
// no worklog and no close_sweep — the import moment. The old always-now()
// value re-derived on every import and could postdate a CLOSED epic's own
// close_sweep.
//
// Both corpus-supplied inputs are bounded by checkBounds (amendment
// epics-created-at-is-bounded-and-shaped): the explicit created_at, and the
// close_sweep the derived branch may anchor on. The worklog-derived candidate
// is not re-checked — resolveEpisode bounded each of those dates already —
// and neither is im.moment, which is the import moment itself. i is the
// epic's position in the corpus section, so a refusal locates the row.
//
// The close_sweep candidate arrives ALREADY resolved, from insertEpics
// (amendment close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store):
// the parse used to hang off the derived branch below, which an explicit
// corpus created_at skips.
func (im *importer) epicCreatedAt(i int, e epicRow, sweep closeSweepForms, earliest map[string]string) (string, error) {
	where := epicLocator(i, e.Slug)
	if e.CreatedAt != "" {
		norm, err := normalizeExplicit(e.CreatedAt)
		if err != nil {
			return "", locateDate(where, "created_at", err)
		}
		if err := im.checkBounds(srcExplicit, norm, where+" created_at"); err != nil {
			return "", err
		}
		return norm, nil
	}
	// earliest[e.Slug] is "" when the epic has no worklog.
	anchor := sweepAnchor(sweep.anchor, earliest[e.Slug])
	if anchor != "" {
		return anchor, nil
	}
	return im.moment, nil
}

// closeSweepForms is one parsed corpus close_sweep in the two §5 forms its
// consumers need: `day` is what epics.close_sweep stores — `epic close`'s own
// day-only form, which §7's R17 judges the column against — and `anchor` is
// the UTC-midnight timestamp of that same day, the shape the derived
// created_at compares and stores. Both come from ONE parse, so the column and
// the anchor cannot disagree. An empty close_sweep yields both empty.
type closeSweepForms struct {
	day    string
	anchor string
}

// resolveCloseSweep canonicalizes a corpus close_sweep, at the import door and
// exactly once (amendment
// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store). Until it
// existed the column took the raw corpus string — the literal word `swept`
// imported at exit 0 — while the ONE place the value was parsed threw the
// parsed result away on an anchor candidate, and did not even run for a row
// that also carried an explicit created_at. So the column held a form no verb
// could write and no R17 predicate could describe.
//
// The value is bounded on its TIMESTAMP form and stored in its DAY form:
// checkBounds compares against im.moment and im.sourceFirst, both canonical
// timestamps, so handing it the day would make a same-day sourceFirst compare
// less and emit a spurious INV-549 line. The stored day is a Format of the
// parsed instant, never a byte slice of the timestamp string.
//
// A non-CLOSED epic's close_sweep is returned untouched: the DDL's cross-field
// CHECK ties a non-empty close_sweep to status = 'CLOSED', so the column is
// empty there — and that CHECK, not this resolver, is what speaks for a corpus
// saying otherwise.
func (im *importer) resolveCloseSweep(e epicRow, where string) (closeSweepForms, error) {
	if e.Status != epicClosed || e.CloseSweep == "" {
		return closeSweepForms{day: e.CloseSweep}, nil
	}
	t, err := parseExplicit(e.CloseSweep)
	if err != nil {
		return closeSweepForms{}, locateDate(where, "close_sweep", err)
	}
	anchor := t.UTC().Format(canonTime)
	if err := im.checkBounds(srcExplicit, anchor, where+" close_sweep"); err != nil {
		return closeSweepForms{}, err
	}
	return closeSweepForms{day: t.UTC().Format(dateOnly), anchor: anchor}, nil
}

// locateDate re-raises a date refusal in the importer's own row-locating
// shape — `epics[] row N (epic "SLUG") FIELD: …` — under the code the parse
// helper already carries, so the door gains a location and no new refusal
// class. A non-coded error (there is none on this path today) rides through
// unchanged rather than losing its identity to a wrap.
func locateDate(where, field string, err error) error {
	if coded, ok := errors.AsType[*cli.CodedError](err); ok {
		return refuseHint(coded.Code, coded.Hint, "%s %s: %s", where, field, coded.Message)
	}
	return err
}

// sweepAnchor chooses between a CLOSED epic's resolved close_sweep candidate
// and the epic's earliest worklog date, so created_at never postdates
// close_sweep. It no longer PARSES: resolveCloseSweep did that at the door,
// and with it the //nolint:nilerr branch that used to swallow an unparseable
// close_sweep is gone — the value is refused before any anchor is derived, so
// no caller can reach this choice with one that failed to parse (amendment
// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store, which
// supersedes the tolerance epics-created-at-is-bounded-and-shaped preserved).
// Either argument may be empty, and "" is the answer when both are.
func sweepAnchor(sweep, earliest string) string {
	if sweep == "" {
		return earliest
	}
	if earliest == "" || sweep < earliest {
		return sweep
	}
	return earliest
}

// earliestWorklog maps each epic to the earliest date among its resolved
// episodes — the deterministic seed for epicCreatedAt.
func earliestWorklog(episodes []resolvedEpisode) map[string]string {
	out := map[string]string{}
	for _, ep := range episodes {
		if cur, ok := out[ep.epic]; !ok || ep.date < cur {
			out[ep.epic] = ep.date
		}
	}
	return out
}

// insertCriteria writes one epic's criteria rows. `where` is the epic
// locator insertEpics already builds — `epics[] row N (epic "…")` — threaded
// in so the met/evidence pre-check below can name the row it refuses (task
// #28); the criteria index is appended in the shape validateCriterionText
// prints, so the two doors locate a criterion the same way.
func (im *importer) insertCriteria(ctx context.Context, tx *sql.Tx, e epicRow, where string) error {
	for i, cr := range e.Criteria {
		met := int64(0)
		if cr.Met {
			met = 1
		}
		// The fifth INSERT site's CHECK is not a status enum — it is
		// `CHECK (met = 0 OR evidence <> '')`, internal/schema/ddl.sql:64 —
		// so this door gets the pre-check its own constraint asks for. The
		// CHECK stays the backstop.
		if cr.Met && cr.Evidence == "" {
			return refuseConstraint(
				"%s criteria[] row %d: a met criterion carries evidence; supply %q, or leave %q false",
				where, i+1, "evidence", "met")
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO epic_criteria (epic, seq, criterion, met, evidence) VALUES (?, ?, ?, ?, ?)`,
			e.Slug, i+1, cr.text(), met, cr.Evidence); err != nil {
			return err //nolint:wrapcheck // the met/evidence CHECK speaks through the mapper
		}
	}
	return nil
}

// worklogStoryStatus maps a story's LAST worklog state onto the status the
// story verbs would have left it in — the derivation materialization uses, so
// a story the corpus never declared lands in the status its own ledger implies
// instead of a constant (#109).
//
// The map has three entries, not four, because the ledger determines the
// status for exactly three of the states. Two story verbs append NO worklog
// row — `story ready` (PLANNED → READY) and `story unblock` (BLOCKED → READY,
// stories.go) — so the ledger is not a bijection onto the status column:
//   - DONE and DISSOLVED are terminal, and nothing transitions out of them, so
//     the last row settles the status (§5.7's "a story's last row is terminal
//     exactly when the story is").
//   - IN-PROGRESS settles it too, by the transition matrix rather than by
//     terminality: every exit from IN-PROGRESS (done, block, dissolve) appends
//     a row, so an IN-PROGRESS row that is LAST cannot have been left.
//   - BLOCKED-ON-OWNER does NOT settle it: `story unblock` moves BLOCKED →
//     READY without appending anything, so a trailing BLOCKED-ON-OWNER row is
//     equally the signature of a BLOCKED story and of an unblocked one. It is
//     therefore absent from the map and falls to the PLANNED floor, which
//     claims neither — writing BLOCKED would also fabricate the block reason
//     the column carries and put the epic into R10's "sanctioned PO-absent
//     state" (§7 R10 (a)) on a guess.
var worklogStoryStatus = map[string]string{
	wlInProgress: storyInProgress,
	wlDone:       storyDone,
	wlDissolved:  storyDissolved,
}

// insertStories writes the explicit stories, then materialises a story for
// every worklog-referenced id that has none (INV-270/445), in the status its
// worklog rows imply; a `V-<n>` reference is exempt (it is a post-close
// validation row, not a story).
//
// It returns the two doors' `import` events rows concatenated and sorted by
// entity (amendment `import-events-cover-stories-and-paths`, §6.2, §10.1;
// task #238). Before it, neither door emitted an Event at all, so a
// non-terminal declared story under a non-terminal, worklog-free epic got no
// events row ever — a reachable corpus shape and not a hypothetical. The
// entity is `storyEntity`'s own §4 form `epic:SLUG/SID`, the one live `story
// add`/`story start` write, which R8 resolves through the ordinary
// story-existence check and which therefore needs no carve-out.
func (im *importer) insertStories(ctx context.Context, tx *sql.Tx,
	stories []storyRow, episodes []resolvedEpisode,
) ([]Event, error) {
	present := map[string]bool{}
	explicit, err := im.insertExplicitStories(ctx, tx, stories, present)
	if err != nil {
		return nil, err
	}
	materialized, err := im.materializeStories(ctx, tx, episodes, present)
	if err != nil {
		return nil, err
	}
	// Sorted by `epic:SLUG/SID`, which orders by epic slug first and story id
	// second, so the trail's order is the instance's and not the corpus's
	// authoring order — and not the accident of which of the two doors wrote
	// the row.
	explicit = append(explicit, materialized...)
	slices.SortFunc(explicit, func(a, b Event) int { return strings.Compare(a.Entity, b.Entity) })
	return explicit, nil
}

// insertExplicitStories writes the corpus stories[]. Both UNIQUE collisions
// the section can produce are clean refusals rather than raw driver strings
// (A7): a row colliding with a live DB story is `story-exists`, and a second
// IN-PROGRESS story for one epic is refuseSecondWIP's `wip` — the WIP-1
// partial index used to speak that one itself (task #156). The epic and the
// id ride `%q` and `bounded` on `refuseIdentifier`'s reasoning (`storyIDShape`
// bounds the digits' shape, not how many of them there are).
//
// Each row it writes carries an `import` events row out with it (amendment
// `import-events-cover-stories-and-paths`): a story that already exists in
// the instance refuses here and so records nothing, matching the live verbs'
// own rule that an events row records a WRITE and not a fact.
func (im *importer) insertExplicitStories(ctx context.Context, tx *sql.Tx,
	stories []storyRow, present map[string]bool,
) ([]Event, error) {
	var events []Event
	for i, s := range stories {
		exists, err := storyExists(ctx, tx, s.Epic, s.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, refuse("story-exists", "story %q/%q already exists in the instance",
				bounded(s.Epic), bounded(s.ID))
		}
		present[s.Epic+"\x00"+s.ID] = true
		status := s.Status
		if status == "" {
			status = storyPlanned
		}
		// The story locator carries the identity pair its siblings carry
		// (`tasks[] row N (task "…")`, `epics[] row N (epic "…")`), reusing
		// the %q/%q spelling the story-exists refusal above already prints.
		where := fmt.Sprintf("stories[] row %d (story %q/%q)", i+1, bounded(s.Epic), bounded(s.ID))
		if err := screenImportStatus(where, "a story", status, rules.StoryStatuses()); err != nil {
			return nil, err
		}
		if err := refuseSecondWIP(ctx, tx, s.Epic, s.ID, status, wipFromStories); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO stories (epic, id, title, status, dod) VALUES (?, ?, ?, ?, ?)`,
			s.Epic, s.ID, s.Title, status, s.Dod); err != nil {
			return nil, err //nolint:wrapcheck // the story id-shape and status CHECKs speak through the mapper
		}
		im.storiesInserted++
		// The status is the corpus-declared one (defaulted to PLANNED above),
		// which is the status the row was WRITTEN with.
		events = append(events, Event{
			Entity: storyEntity(s.Epic, s.ID), Event: evImport,
			Detail: "import " + status,
		})
	}
	return events, nil
}

// materializeStories writes a story for every worklog-referenced id that has
// none (INV-270/445), in the status that id's own episodes imply; a `V-<n>`
// reference is exempt. Backfilling episodes onto a story that already exists
// in the DB is legitimate (§10 partial migration), so an existing story is
// skipped silently rather than crashing on the UNIQUE constraint (A7).
//
// The status is derived, not constant (#109). A constant PLANNED made the
// door produce state that violates the instance's own rules by construction:
// a DONE episode with a commits cell is exactly R6's second direction ("DONE
// worklog row ⇒ DONE story", spec:§7 R6), so such a corpus imported GREEN and
// left `verify` red and `load` refusing — at the pre-rename battery, exit 2 —
// the very dump that import had just refreshed. Deriving cannot produce that:
// the state the story verbs would have written is the state the story would
// hold, per §5.7's "a story's last row is terminal exactly when the story is".
// The `blocked` reason column is deliberately NOT filled from the episode's
// note: a corpus note is free text, not the block reason `story block` puts
// in both places, and materialization invents nothing it was not given.
//
// Each row it writes carries an `import` events row out with it (amendment
// `import-events-cover-stories-and-paths`), in the DERIVED status the row was
// written with; a story already present in the instance is skipped here and
// so records nothing, this door writing no row for it.
func (im *importer) materializeStories(ctx context.Context, tx *sql.Tx,
	episodes []resolvedEpisode, present map[string]bool,
) ([]Event, error) {
	var events []Event
	for _, ep := range episodes {
		key := ep.epic + "\x00" + ep.story
		if strings.HasPrefix(ep.story, vRowPrefix) || present[key] {
			continue
		}
		present[key] = true
		exists, err := storyExists(ctx, tx, ep.epic, ep.story)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}
		status := lastEpisodeStatus(episodes, ep.epic, ep.story)
		// A DEFENSIVE assertion, not a corpus refusal, and stated as such
		// rather than counted as coverage (task #28): the status here is
		// DERIVED, not declared — lastEpisodeStatus returns storyPlanned on
		// both fall-through branches and otherwise a value of the closed
		// worklogStoryStatus map, every member of which is a story-status
		// constant. No corpus reaches this today; it exists so a future
		// worklog-state mapping cannot silently route an unknown status into
		// the INSERT.
		where := fmt.Sprintf("materialized story %q/%q", bounded(ep.epic), bounded(ep.story))
		if err := screenImportStatus(where, "a story", status, rules.StoryStatuses()); err != nil {
			return nil, err
		}
		if err := refuseSecondWIP(ctx, tx, ep.epic, ep.story, status, wipFromWorklog); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO stories (epic, id, title, status) VALUES (?, ?, ?, ?)`,
			ep.epic, ep.story, ep.story, status); err != nil {
			return nil, err //nolint:wrapcheck // the story id-shape CHECK speaks through the mapper
		}
		im.storiesInserted++
		events = append(events, Event{
			Entity: storyEntity(ep.epic, ep.story), Event: evImport,
			Detail: "import " + status,
		})
	}
	return events, nil
}

// The clause naming WHICH corpus construct put the second story mid-flight.
// One refusal serves both story doors, and neither claims the other's
// evidence: the explicit section DECLARES a status, the worklog IMPLIES one.
const (
	wipFromStories = "its stories section declares"
	wipFromWorklog = "its worklog leaves"
)

// refuseSecondWIP keeps the WIP-1 invariant a NAMED refusal instead of a raw
// driver string. Deriving a materialized story's status (#109) made
// IN-PROGRESS reachable from the worklog, and `wip_one_per_epic` (schema §5.7)
// admits one such story per epic, so a corpus that leaves two of an epic's
// stories mid-flight describes an instance the schema cannot hold. The door
// refuses it the way `story start` does — same `wip` code, both story ids
// named — rather than letting the partial index speak the message, which is
// the discipline insertExplicitStories and insertPaths follow for their own
// UNIQUE collisions (A7). Both story doors call it: the explicit section
// used to reach the partial index unguarded and surface the driver's
// `UNIQUE constraint failed: stories.epic` (task #156), while the story-
// exists refusal the adjoining code carries covers a DIFFERENT collision.
//
// The check runs inside the import transaction, so it sees both the
// instance's existing stories (a partial migration) and the rows this batch
// has already written — including an earlier explicit story of the same
// batch, which is how one corpus section refuses against itself.
func refuseSecondWIP(ctx context.Context, tx *sql.Tx, epic, story, status, source string) error {
	if status != storyInProgress {
		return nil
	}
	var incumbent string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM stories WHERE epic = ? AND status = ? ORDER BY id LIMIT 1`,
		epic, storyInProgress).Scan(&incumbent)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("wip lookup: %w", err)
	}
	return refuse("wip",
		"WIP limit: epic %q already holds IN-PROGRESS story %s, and %s "+
			"%s mid-flight too; one of them ends in the corpus",
		bounded(epic), bounded(incumbent), source, bounded(story))
}

// lastEpisodeStatus is the status one story's episodes imply: the status
// mapped from the LAST of them, "last" read in the order the rows will be
// appended in — resolved date first, corpus order as the tiebreak (amendment
// `import-worklog-ordering-is-an-operation`, the same key insertWorklog sorts
// by). Reading the corpus order instead would settle the story by whichever
// row the file happened to list last, which is exactly the order that
// amendment says the importer produces rather than inherits.
//
// PLANNED is the floor for everything the map does not settle — a trailing
// BLOCKED-ON-OWNER row, and any state a future schema adds: a non-terminal
// status asserts nothing R6 or R12 must then cross-check, and PLANNED is a
// home for R10 (a) rather than a state a reader must interpret. The no-episode
// arm is unreachable from materializeStories (it is called with the id's own
// episode in hand) and is written so the function is total.
func lastEpisodeStatus(episodes []resolvedEpisode, epic, story string) string {
	var last *resolvedEpisode
	for i, ep := range episodes {
		if ep.epic != epic || ep.story != story {
			continue
		}
		if last == nil || ep.date > last.date ||
			(ep.date == last.date && ep.order > last.order) {
			last = &episodes[i]
		}
	}
	if last == nil {
		return storyPlanned
	}
	if status, ok := worklogStoryStatus[last.state]; ok {
		return status
	}
	return storyPlanned
}

// storyExists reports whether the instance already holds a (epic, id) story.
func storyExists(ctx context.Context, tx *sql.Tx, epic, id string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM stories WHERE epic = ? AND id = ?`, epic, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("story lookup: %w", err)
	}
	return true, nil
}

// insertTasks writes each task homed (INV-448: a future increment sets its
// epic and is never parked), pairs a DUPLICATE's dup_of with its duplicates
// link (A1), and returns one import events row per imported task. R12 requires
// only the terminal ones; the extra rows are the INV-056/440 backfill marking
// (a backdated OPEN task is otherwise indistinguishable from a genuine old
// one), and R8 resolves each `#id` (A5).
//
// The second return is the assigned id of each task in CORPUS POSITION ORDER
// (amendment `corpus-tasks-carry-links-and-artifacts`): a `links[].target`
// spelled `tasks[N]` cannot resolve until every task in the batch has an
// AUTOINCREMENT id — the exact premise validateDupTarget states for why
// `dup_of` points only at an already-present task — so the ids are threaded
// out of the one loop that assigns them rather than re-queried afterwards.
func (im *importer) insertTasks(ctx context.Context, tx *sql.Tx, tasks []resolvedTask) ([]Event, []int64, error) {
	var events []Event
	taskIDs := make([]int64, 0, len(tasks))
	for i, t := range tasks {
		status := t.in.Status
		if status == "" {
			status = statusTriage
		}
		// resolveTasks appends one resolvedTask per corpus row in order, so
		// this index IS the corpus's own position — the same locator
		// validateIdentifiers builds at the pre-transaction door.
		where := fmt.Sprintf("tasks[] row %d (task %q)", i+1, bounded(t.in.Title))
		if err := screenImportStatus(where, "a task", status, statusVocabulary); err != nil {
			return nil, nil, err
		}
		var epicVal, dupVal any
		if t.in.Epic != "" {
			epicVal = t.in.Epic
		}
		if t.in.DupOf != 0 {
			if err := validateDupTarget(ctx, tx, t.in); err != nil {
				return nil, nil, err
			}
			dupVal = t.in.DupOf
		}
		var id int64
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO tasks (title, status, status_note, epic, dup_of, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			t.in.Title, status, t.note, epicVal, dupVal, t.date, t.date).Scan(&id); err != nil {
			return nil, nil, err //nolint:wrapcheck // the terminal-state CHECKs speak through the mapper
		}
		taskIDs = append(taskIDs, id)
		if dupVal != nil {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO task_links (from_task, to_task, type) VALUES (?, ?, 'duplicates')`,
				id, dupVal); err != nil {
				return nil, nil, err //nolint:wrapcheck // the link CHECKs speak through the mapper
			}
		}
		events = append(events, Event{
			Entity: ref.TaskRef(id), Event: evImport,
			Detail: fmt.Sprintf("import %s (date:%s)", status, t.source),
		})
	}
	return events, taskIDs, nil
}

// validateDupTarget checks a DUPLICATE task's dup_of BEFORE insert: the target
// must resolve to an existing task (a corpus author cannot know a batch
// AUTOINCREMENT id, so it points at an already-present task) and must not
// itself be DUPLICATE (R7 forbids chains; this refuses one up front rather
// than surfacing a raw driver error). Both refusals bound the title, which is
// unbounded prose gated only by §8.1 — `validateFutureIncrement`'s reasoning.
func validateDupTarget(ctx context.Context, tx *sql.Tx, t taskRowIn) error {
	var targetStatus string
	err := tx.QueryRowContext(ctx, `SELECT status FROM tasks WHERE id = ?`, t.DupOf).Scan(&targetStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return refuse("dup-target", "task %q is dup_of #%d, which does not exist", bounded(t.Title), t.DupOf)
	}
	if err != nil {
		return fmt.Errorf("dup_of lookup: %w", err)
	}
	if targetStatus == statusDuplicate {
		return refuse("dup-target", "task %q is dup_of #%d, itself DUPLICATE (no chains)",
			bounded(t.Title), t.DupOf)
	}
	return nil
}

// ---- a JSON task row's links[] and artifacts[] ----
//
// Amendment `corpus-tasks-carry-links-and-artifacts` (task #242, §6.2, §10.1).
// A rehearsal import left 17 R13 advisories ("OPEN tasks with no live `home`
// link") because the corpus format had no field on a task row for either a
// task-to-task relation or a task-to-artifact link: R13 then read a
// `task_artifacts` row of role `home` and never `tasks.epic`, the one field
// that did exist (it has since narrowed to the task with no epic, amendment
// `r13-watches-the-standalone-task`).

// absoluteLinkTarget and positionalLinkTarget are the two — and only two —
// spellings a `links[].target` may take. They name DISJOINT id spaces: `#id`
// is a task that existed BEFORE this batch (the shape `dup_of` already
// resolves against, for validateDupTarget's own stated reason), while
// `tasks[N]` is a 0-based position in THIS corpus's `tasks[]`.
var (
	absoluteLinkTarget   = regexp.MustCompile(`^#(\d+)$`)
	positionalLinkTarget = regexp.MustCompile(`^tasks\[(\d+)\]$`)
)

// errTaskIDsNotPerRow guards the invariant the positional spelling rests on:
// resolveTasks appends one resolvedTask per corpus row in order, so insertTasks
// returns exactly one id per row. It is an internal-consistency failure, not a
// corpus refusal, and carries no §6.1 code for that reason.
var errTaskIDsNotPerRow = errors.New("task ids are not one per corpus row")

// resolvedTaskLink and resolvedTaskArtifact carry one entry that has cleared
// every stage through to the write phase, so no stage's work is redone there.
type resolvedTaskLink struct {
	from, to int64
	linkType string
}

type resolvedTaskArtifact struct {
	task     int64
	artifact int64
	role     string
}

// seenTaskArtifact remembers where one task's `artifacts[]` first resolved a
// given artifact id, so a repeat can name the entry it collides with. The
// role is carried because `task_artifacts`' key does not include it: a repeat
// under a DIFFERENT role collides exactly as a repeat under the same one, and
// the incumbent role is the part the operator cannot see from the corpus.
type seenTaskArtifact struct {
	at   int
	role string
}

// insertTaskLinksAndArtifacts validates and writes every JSON task row's
// `links[]` and `artifacts[]`, running AFTER insertTasks so a same-batch
// `tasks[N]` target has an id to resolve against.
//
// It runs four strict stages — shape, vocabulary, target resolution, artifact
// existence — and every one of them completes over the WHOLE corpus before
// the first `task_links` or `task_artifacts` row is written, so a corpus with
// one bad entry anywhere in `tasks[]` writes none of them: the discipline
// every other importer door already keeps. It returns no []Event: the
// unconditional per-task `import` row insertTasks already writes is the row a
// reader consults for "this task was touched by this import", and a further
// row per link or per artifact would be scope the amendment does not open.
//
// What it deliberately does NOT reproduce is `rel add`'s cycle detection and
// its LABEL/DUPLICATE target screening (relations.go): reproducing cycle
// detection across a whole corpus batch is materially more code than this
// amendment's scope, so the plain `task_links` CHECKs and foreign keys stay
// the only backstop for those two shapes — narrower coverage than the live
// verb's, named here rather than silently assumed equivalent.
func insertTaskLinksAndArtifacts(ctx context.Context, tx *sql.Tx,
	rows []taskRowIn, taskIDs []int64,
) error {
	if len(rows) != len(taskIDs) {
		return fmt.Errorf("%w: %d assigned for %d corpus rows", errTaskIDsNotPerRow, len(taskIDs), len(rows))
	}
	if err := checkTaskLinkShape(rows); err != nil {
		return err
	}
	if err := checkTaskLinkVocabulary(rows); err != nil {
		return err
	}
	links, err := resolveTaskLinkTargets(ctx, tx, rows, taskIDs)
	if err != nil {
		return err
	}
	arts, err := resolveTaskArtifacts(ctx, tx, rows, taskIDs)
	if err != nil {
		return err
	}
	for _, l := range links {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO task_links (from_task, to_task, type) VALUES (?, ?, ?)`,
			l.from, l.to, l.linkType); err != nil {
			return err //nolint:wrapcheck // the link CHECKs speak through the mapper
		}
	}
	for _, a := range arts {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO task_artifacts (task, artifact, role) VALUES (?, ?, ?)`,
			a.task, a.artifact, a.role); err != nil {
			return err //nolint:wrapcheck // the role CHECK and the PK speak through the mapper
		}
	}
	return nil
}

// taskArrayLocator is insertTasks's own `tasks[] row %d (task %q)` locator,
// restated so a links/artifacts refusal points at the same row the status and
// date refusals point at. The title is bounded for those doors' reason: it is
// unbounded corpus prose landing in a diagnostic an agent reads.
func taskArrayLocator(i int, t taskRowIn) string {
	return fmt.Sprintf("tasks[] row %d (task %q)", i+1, bounded(t.Title))
}

// checkTaskLinkShape is stage one: a blank required field, refused `usage`
// naming the row, the array, the 0-based index within it and the field left
// empty — the shape the door's other blank-field refusals already compose.
func checkTaskLinkShape(rows []taskRowIn) error {
	for i, t := range rows {
		where := taskArrayLocator(i, t)
		for j, l := range t.Links {
			if l.Type == "" {
				return refuse("usage", "%s: links[%d] has an empty type", where, j)
			}
			if l.Target == "" {
				return refuse("usage", "%s: links[%d] has an empty target", where, j)
			}
		}
		for j, a := range t.Artifacts {
			if a.Path == "" {
				return refuse("usage", "%s: artifacts[%d] has an empty path", where, j)
			}
			if a.Role == "" {
				return refuse("usage", "%s: artifacts[%d] has an empty role", where, j)
			}
		}
	}
	return nil
}

// checkTaskLinkVocabulary is stage two. `links[].type` is the three-value set
// `rel add` offers, `duplicates` excluded because `dup_of` is its single
// writer (schema §5.6) — the two refusals mirror relType's own two for the
// identical mistake. `artifacts[].role` goes through checkLinkRole UNCHANGED,
// so a role outside §5.8's vocabulary meets the live door's `constraint`
// refusal and its message word for word: one violation, one spelling.
func checkTaskLinkVocabulary(rows []taskRowIn) error {
	for i, t := range rows {
		where := taskArrayLocator(i, t)
		for j, l := range t.Links {
			switch l.Type {
			case relDepends, relRelates, relSupersedes:
			case relDuplicates:
				return refuse("usage",
					"%s: links[%d] has no duplicates type; the row's own dup_of is its single writer", where, j)
			default:
				return refuse("usage", "%s: links[%d] unknown relation type %q", where, j, bounded(l.Type))
			}
		}
		for _, a := range t.Artifacts {
			if err := checkLinkRole(a.Role); err != nil {
				return err
			}
		}
	}
	return nil
}

// resolveTaskLinkTargets is stage three, run only once every row's shape and
// vocabulary have passed. It also refuses a link a task declares on itself —
// `constraint`, ahead of `task_links`' own `CHECK (from_task <> to_task)`,
// the relationship checkLinkRole holds to the role CHECK.
func resolveTaskLinkTargets(ctx context.Context, tx *sql.Tx,
	rows []taskRowIn, taskIDs []int64,
) ([]resolvedTaskLink, error) {
	batch := make(map[int64]int, len(taskIDs))
	for n, id := range taskIDs {
		batch[id] = n
	}
	var out []resolvedTaskLink
	for i, t := range rows {
		where := taskArrayLocator(i, t)
		for j, l := range t.Links {
			to, err := resolveLinkTarget(ctx, tx, where, j, l.Target, taskIDs, batch)
			if err != nil {
				return nil, err
			}
			if to == taskIDs[i] {
				return nil, refuseConstraint(
					"%s: links[%d] targets its own task #%d; a link joins two tasks", where, j, to)
			}
			out = append(out, resolvedTaskLink{from: taskIDs[i], to: to, linkType: l.Type})
		}
	}
	return out, nil
}

// resolveLinkTarget reads one target in the two spellings and nothing else.
//
// An absolute `#id` that resolves to a task THIS BATCH inserted is refused
// `usage` naming the position to use instead: a corpus author cannot know a
// batch's AUTOINCREMENT id in advance — validateDupTarget's own premise — so
// such an id is never an intention, only a corpus written against one
// instance and imported into another.
func resolveLinkTarget(ctx context.Context, tx *sql.Tx, where string, j int,
	target string, taskIDs []int64, batch map[int64]int,
) (int64, error) {
	if m := absoluteLinkTarget.FindStringSubmatch(target); m != nil {
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return 0, refuse("usage", "%s: links[%d] target %q is not a task id", where, j, bounded(target))
		}
		if n, inBatch := batch[id]; inBatch {
			return 0, refuse("usage",
				"%s: links[%d] target #%d names task %d of this batch; spell it tasks[%d]",
				where, j, id, n+1, n)
		}
		var one int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM tasks WHERE id = ?`, id).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, refuse("not-found", "%s: links[%d] target #%d does not exist", where, j, id)
		}
		if err != nil {
			return 0, fmt.Errorf("link target lookup: %w", err)
		}
		return id, nil
	}
	if m := positionalLinkTarget.FindStringSubmatch(target); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil || n >= len(taskIDs) {
			return 0, refuse("not-found",
				"%s: links[%d] target %q is past this corpus's tasks[], which has %d row(s)",
				where, j, bounded(target), len(taskIDs))
		}
		return taskIDs[n], nil
	}
	return 0, refuse("usage",
		"%s: links[%d] target %q is neither an absolute #<id> nor a same-batch tasks[<n>]",
		where, j, bounded(target))
}

// resolveTaskArtifacts is stage four, reusing ensureArtifact UNCHANGED: the
// `(class, scope)` must already be a registered path_dictionary row — from
// this corpus's own paths[] section or already in the instance — and, unless
// the class is ephemeral, the file must exist under the registered root at
// import time. Both refusals are `not-found`, the live `link` door's own.
//
// ensureArtifact is the existence check AND the artifacts-row resolver, so it
// is called here once and its id carried to the write phase rather than
// called a second time there. A row it creates for an entry that clears the
// stage is undone with the rest of the batch if a LATER entry fails, the
// import transaction being what "nothing is written" means at this door.
//
// It also refuses a task whose `artifacts[]` names one artifact twice —
// `constraint`, ahead of `task_artifacts`' own `PRIMARY KEY (task, artifact)`,
// the relationship checkLinkRole holds to the role CHECK and refuseExistingLink
// holds to this very key at the live `link` door (§6.1's composed
// constraint-refusal rule, task #251). The map is keyed on the RESOLVED
// artifact id and not on the corpus spelling, because two spellings of one
// reference resolve to one row and collide on insert; it is per task, the key
// being `(task, artifact)`, so two tasks may name the same artifact.
func resolveTaskArtifacts(ctx context.Context, tx *sql.Tx,
	rows []taskRowIn, taskIDs []int64,
) ([]resolvedTaskArtifact, error) {
	var out []resolvedTaskArtifact
	for i, t := range rows {
		where := taskArrayLocator(i, t)
		seen := make(map[int64]seenTaskArtifact, len(t.Artifacts))
		for j, a := range t.Artifacts {
			art, err := ref.Parse(a.Path)
			// The §4 grammar reads a bare integer as a TASK, so the kind is
			// checked as well as the parse: `"5"` is a well-formed reference
			// and not an artifact one.
			if err != nil || art.Kind != ref.Artifact {
				return nil, refuse("usage",
					"%s: artifacts[%d] path %q is not a CLASS[@SCOPE]:RELPATH artifact reference",
					where, j, bounded(a.Path))
			}
			id, err := ensureArtifact(ctx, tx, art, "")
			if err != nil {
				return nil, err
			}
			if prev, repeat := seen[id]; repeat {
				return nil, refuseConstraint(
					"%s: artifacts[%d] path %q is already linked by artifacts[%d] with role %q; "+
						"one task links an artifact once", where, j, bounded(a.Path), prev.at, prev.role)
			}
			seen[id] = seenTaskArtifact{at: j, role: a.Role}
			out = append(out, resolvedTaskArtifact{task: taskIDs[i], artifact: id, role: a.Role})
		}
	}
	return out, nil
}

// insertWorklog orders each epic's episodes chronologically (by derived
// date, stable tiebreak by input order — INV-269/443), assigns contiguous
// seq continuing from the epic's high-water, INSERTs in that order so the
// contiguity trigger sees them ascending, and returns each epic's
// date-source map in seq order. An epic whose high-water is non-zero is
// refused instead of appended to.
func (im *importer) insertWorklog(ctx context.Context, tx *sql.Tx,
	episodes []resolvedEpisode,
) (map[string][]string, error) {
	byEpic := map[string][]resolvedEpisode{}
	var epicOrder []string
	for _, ep := range episodes {
		if _, seen := byEpic[ep.epic]; !seen {
			epicOrder = append(epicOrder, ep.epic)
		}
		byEpic[ep.epic] = append(byEpic[ep.epic], ep)
	}
	sourceMap := map[string][]string{}
	for _, epic := range epicOrder {
		rows := byEpic[epic]
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].date != rows[j].date {
				return rows[i].date < rows[j].date
			}
			return rows[i].order < rows[j].order
		})
		base, err := maxSeq(ctx, tx, epic)
		if err != nil {
			return nil, err
		}
		// An epic that already carries worklog rows refuses the corpus that
		// supplies more (amendment `reimport-into-a-carrying-epic-refuses`).
		// The loop walks only epics the corpus supplies rows for, so a
		// non-zero high-water here IS the collision. The refusal precedes
		// every INSERT of this section and the transaction rejects the whole
		// batch: the worklog is append-only, so rows appended twice can never
		// be withdrawn. An epic with zero rows stays importable-into. The
		// slug rides `bounded` and `%q` on `insertEpics`' reasoning — a
		// corpus-supplied value never reaches a refusal message unbounded.
		if base > 0 {
			return nil, refuse("worklog-exists",
				"epic %q already carries worklog rows; importing more would append duplicates "+
					"the append-only worklog cannot withdraw", bounded(epic))
		}
		for i, ep := range rows {
			seq := base + int64(i) + 1
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO worklog (epic, seq, story, date, state, commits, gate, review, note)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				epic, seq, ep.story, ep.date, ep.state, ep.commits, ep.gate, ep.review, ep.note); err != nil {
				return nil, err //nolint:wrapcheck // the contiguity trigger and CHECKs speak through the mapper
			}
			sourceMap[epic] = append(sourceMap[epic], fmt.Sprintf("%d:%s", seq, ep.source))
		}
	}
	return sourceMap, nil
}

func maxSeq(ctx context.Context, tx *sql.Tx, epic string) (int64, error) {
	var base int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) FROM worklog WHERE epic = ?`, epic).Scan(&base); err != nil {
		return 0, fmt.Errorf("worklog seq: %w", err)
	}
	return base, nil
}

// epicEvents emits one import events row per epic that is terminal (R12's
// per-entity trail), received worklog rows (its source map), or received a
// terminal story row. An epic matching several of the three gets a single
// row, carrying the map when it has one; an epic with no worklog rows gets
// an empty-detail marker; the union is walked in slug order so the batch is
// deterministic.
//
// The terminal-story clause is R12's story half (amendment
// `r12-story-half-names-its-discriminator`, §10): a DISSOLVED story matches
// through its own DISSOLVED worklog row or through the epic's import row,
// and the explicit `stories` section is the one lawful producer of a
// terminal story with NO worklog row at all — `--legacy` gates the status,
// not the ledger. Without this clause a stories-only legacy corpus imported
// green and left `verify` R12-red on the state the door had just written
// (probed empirically before the clause landed).
func epicEvents(epics []epicRow, stories []storyRow, sourceMap map[string][]string) []Event {
	need := map[string]bool{}
	for _, e := range epics {
		if epicTerminal[e.Status] {
			need[e.Slug] = true
		}
	}
	// The corpus's explicit stories only: a materialized story's epic
	// received the worklog rows that materialized it, so it is already in
	// the source map below.
	for _, s := range stories {
		if storyTerminal[s.Status] {
			need[s.Epic] = true
		}
	}
	for slug := range sourceMap {
		need[slug] = true
	}
	slugs := make([]string, 0, len(need))
	for slug := range need {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)
	events := make([]Event, 0, len(slugs))
	for _, slug := range slugs {
		events = append(events, Event{
			Entity: epicPrefix + slug, Event: evImport,
			Detail: strings.Join(sourceMap[slug], " "),
		})
	}
	return events
}
