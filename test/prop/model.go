// Package prop holds the model the property suite drives the tracker
// against: the three transition matrices of the schema, transcribed, and a
// hand-maintained mirror of the entity state a sequence of verbs produces.
//
// It is a non-test package for one reason: the suite's own tests read it,
// and a model that lived inside the test file would be indistinguishable
// from the assertions it is supposed to be checked against. Nothing here
// imports the binary — it is arithmetic over statuses, so a disagreement
// between it and the database is a finding about the database, never a
// shared bug.
//
// The matrices below are transcribed from `internal/schema/ddl.sql`'s
// `tasks_transition`, `stories_transition` and `epics_transition` triggers
// (spec §5.3, §5.5, §5.7). They are the "matrix-derived preconditions" of
// design case TC-SW-20: the generator proposes only edges the matrix
// admits, and the suite asserts that no other edge is ever observed in the
// database.
package prop

import "slices"

// Task statuses (§5.5).
const (
	TaskOpen      = "OPEN"
	TaskInReview  = "IN-REVIEW"
	TaskTriage    = "NEEDS-TRIAGE"
	TaskDone      = "DONE"
	TaskWontDo    = "WONT-DO"
	TaskDuplicate = "DUPLICATE"
	TaskLabel     = "LABEL"
)

// Story statuses (§5.7).
const (
	StoryPlanned    = "PLANNED"
	StoryReady      = "READY"
	StoryBlocked    = "BLOCKED"
	StoryInProgress = "IN-PROGRESS"
	StoryDone       = "DONE"
	StoryDissolved  = "DISSOLVED"
)

// Epic statuses (§5.3).
const (
	EpicBacklog   = "BACKLOG"
	EpicActive    = "ACTIVE"
	EpicPaused    = "PAUSED"
	EpicClosed    = "CLOSED"
	EpicDissolved = "DISSOLVED"
)

// TaskMatrix is `tasks_transition`: OLD.status → the NEW.status values the
// trigger admits. The self-edge (OLD = NEW) is the trigger's first clause
// and is admitted for every status, so it is not listed per row.
var TaskMatrix = map[string][]string{
	TaskOpen:      {TaskInReview, TaskTriage, TaskDone, TaskWontDo, TaskDuplicate},
	TaskInReview:  {TaskOpen, TaskTriage, TaskDone, TaskWontDo, TaskDuplicate},
	TaskTriage:    {TaskOpen, TaskInReview, TaskDone, TaskWontDo, TaskDuplicate},
	TaskDone:      {TaskOpen},
	TaskWontDo:    {TaskOpen},
	TaskDuplicate: {TaskOpen},
	TaskLabel:     {},
}

// StoryMatrix is `stories_transition`; DONE and DISSOLVED are terminal.
var StoryMatrix = map[string][]string{
	StoryPlanned:    {StoryReady, StoryBlocked, StoryDissolved},
	StoryReady:      {StoryInProgress, StoryBlocked, StoryDissolved},
	StoryBlocked:    {StoryReady, StoryDissolved},
	StoryInProgress: {StoryDone, StoryBlocked, StoryDissolved},
	StoryDone:       {},
	StoryDissolved:  {},
}

// EpicMatrix is `epics_transition`; CLOSED and DISSOLVED are terminal.
var EpicMatrix = map[string][]string{
	EpicBacklog:   {EpicActive, EpicDissolved},
	EpicActive:    {EpicPaused, EpicClosed, EpicDissolved},
	EpicPaused:    {EpicActive, EpicClosed, EpicDissolved},
	EpicClosed:    {},
	EpicDissolved: {},
}

// MatrixAdmits answers whether a matrix admits the observed edge. A
// self-edge is admitted everywhere (the triggers' first clause); an
// unknown source status is admitted by nothing, because a status outside
// the declared domain is itself the violation the caller reports.
func MatrixAdmits(matrix map[string][]string, from, to string) bool {
	if from == to {
		_, known := matrix[from]
		return known
	}
	return slices.Contains(matrix[from], to)
}

// WorklogRow mirrors one `worklog` row as the model needs it: enough to
// decide whether a correction may target it (§7 R4 — an ORIGINAL row of
// the same story, in the same state, at a smaller seq).
type WorklogRow struct {
	Seq        int
	Story      string
	State      string
	Correction bool
}

// Epic mirrors one epic row plus the children whose state its own verbs
// read: `epic close` reads every story and criterion, `epic dissolve`
// reads the IN-PROGRESS stories.
type Epic struct {
	Status string
	// Stories maps story id → status. Ids are allocated S1, S2, … by
	// `story add`, which is why the model tracks the next one rather than
	// choosing it.
	Stories   map[string]string
	NextStory int
	// Criteria is the count of `epic_criteria` rows (seq 1..Criteria) and
	// Met the subset flipped by `criteria met`. The suite adds only
	// owner-attested criteria, so `criteria check` never runs a command.
	Criteria int
	Met      map[int]bool
	Worklog  []WorklogRow
	// ClosedByVerb records the provenance §6.4 scopes its carve-outs by.
	// Every CLOSED epic the suite produces got there through `epic close`,
	// so it is true exactly when Status is CLOSED; it is kept as a field
	// because the carve-out is about provenance, not status.
	ClosedByVerb bool
	// NextV is the next V-row ordinal for post-close validation rows.
	NextV int
}

// Terminal reports whether the epic refuses the writes §6.4 lists.
func (e *Epic) Terminal() bool { return e.Status == EpicClosed || e.Status == EpicDissolved }

// Task mirrors one `tasks` row.
type Task struct {
	Status string
	Parked bool
	// Epic is the home epic slug, empty when the task is unhomed.
	Epic string
	// DupOf is the canonical task id, 0 when the task is not a DUPLICATE.
	DupOf int
}

// Link is one `task_links` edge.
type Link struct {
	From int
	Type string
	To   int
}

// Model is the whole expected database state. It carries no clock, no
// text and no ids beyond the ones the verbs allocate: every field here is
// something an assertion reads back out of SQLite.
type Model struct {
	Epics    map[string]*Epic
	Tasks    map[int]*Task
	NextTask int
	Links    []Link
	// Artifacts counts the artifact rows created so far, which is what
	// makes each generated relpath distinct.
	Artifacts int
}

// NewModel returns the state a freshly `init`-ed tracker is in: no epic,
// no task, and the first task id SQLite will allocate.
func NewModel() *Model {
	return &Model{
		Epics:    map[string]*Epic{},
		Tasks:    map[int]*Task{},
		NextTask: 1,
		Links:    nil,
	}
}

// HasLink answers whether the edge already exists — `rel add` refuses a
// duplicate through the composite PRIMARY KEY.
func (m *Model) HasLink(from int, typ string, to int) bool {
	return slices.Contains(m.Links, Link{From: from, Type: typ, To: to})
}

// DependsReaches answers whether `to` already reaches `from` through
// `depends` edges, which is the cycle `rel add` refuses (§5.6: acyclicity
// is computed PER LINK TYPE).
func (m *Model) DependsReaches(typ string, from, to int) bool {
	seen := map[int]bool{}
	var walk func(int) bool
	walk = func(n int) bool {
		if n == from {
			return true
		}
		if seen[n] {
			return false
		}
		seen[n] = true
		for _, l := range m.Links {
			if l.Type == typ && l.From == n && walk(l.To) {
				return true
			}
		}
		return false
	}
	return walk(to)
}

// IsCanonicalOf answers whether some task points its dup_of at id, which
// `set-status DUPLICATE` refuses as a chain.
func (m *Model) IsCanonicalOf(id int) bool {
	for _, t := range m.Tasks {
		if t.DupOf == id {
			return true
		}
	}
	return false
}

// Closeable evaluates §6.4's six conditions against the model. Conditions
// (2) and (5) are satisfied by construction — every episode row the suite
// writes comes from a story verb, so a story's last original episode is
// terminal exactly when the story is, and every DONE story carries the
// DONE row with commits `story done` appended — and they are stated here
// so that the list is the six the specification names, not the four this
// generator happens to be able to break.
func (m *Model) Closeable(slug string) bool {
	e, ok := m.Epics[slug]
	if !ok || (e.Status != EpicActive && e.Status != EpicPaused) {
		return false // `close` works from ACTIVE or PAUSED (§6.2)
	}

	return m.storiesTerminal(e) && // (1) and (6)
		m.lastEpisodesTerminal(e) && // (2)
		m.criteriaMet(e) && // (3)
		!m.hasOpenHomedTask(slug) && // (4)
		m.doneStoriesHaveCommits(e) // (5)
}

// isStoryID is close condition (2)'s `story GLOB 'S[0-9]*'` domain test.
func isStoryID(s string) bool {
	if len(s) < 2 || s[0] != 'S' {
		return false
	}
	return s[1] >= '0' && s[1] <= '9'
}

// Dissolvable is `epic dissolve`'s precondition set (§6.2): a non-terminal
// epic with no IN-PROGRESS story and no OPEN / IN-REVIEW / NEEDS-TRIAGE
// task homed to it.
func (m *Model) Dissolvable(slug string) bool {
	e, ok := m.Epics[slug]
	if !ok || e.Terminal() {
		return false
	}
	for _, st := range e.Stories {
		if st == StoryInProgress {
			return false
		}
	}

	return !m.hasOpenHomedTask(slug)
}

// WIPTaken answers whether the epic's one IN-PROGRESS slot is occupied
// (the `wip_one_per_epic` partial unique index, §5.7).
func (m *Model) WIPTaken(slug string) bool {
	for _, st := range m.Epics[slug].Stories {
		if st == StoryInProgress {
			return true
		}
	}
	return false
}

// storiesTerminal is close conditions (1) and (6): at least two stories,
// every one of them terminal.
func (m *Model) storiesTerminal(e *Epic) bool {
	const minStories = 2
	if len(e.Stories) < minStories {
		return false
	}
	for _, st := range e.Stories {
		if st != StoryDone && st != StoryDissolved {
			return false
		}
	}

	return true
}

// criteriaMet is close condition (3) for the attested criteria this suite
// writes; a runnable criterion would be re-executed by the verb instead.
func (m *Model) criteriaMet(e *Epic) bool {
	for seq := 1; seq <= e.Criteria; seq++ {
		if !e.Met[seq] {
			return false
		}
	}

	return true
}

// hasOpenHomedTask is close condition (4) and `epic dissolve`'s second
// blocker: both read the same task set.
func (m *Model) hasOpenHomedTask(slug string) bool {
	for _, t := range m.Tasks {
		if t.Epic != slug {
			continue
		}
		if t.Status == TaskOpen || t.Status == TaskInReview || t.Status == TaskTriage {
			return true
		}
	}

	return false
}

// lastEpisodesTerminal is close condition (2): the LAST non-correction
// worklog row of every story is terminal. V-rows are outside the
// condition's domain (§6.4's qualifier) and are skipped.
func (m *Model) lastEpisodesTerminal(e *Epic) bool {
	last := map[string]string{}
	for _, w := range e.Worklog {
		if w.Correction || !isStoryID(w.Story) {
			continue
		}
		last[w.Story] = w.State
	}
	for _, state := range last {
		if state != StoryDone && state != StoryDissolved {
			return false
		}
	}
	return true
}

// doneStoriesHaveCommits is close condition (5). `story done` is the only
// producer of a DONE episode here and it requires --commits, so the model
// records the row's existence and the condition reads it.
func (m *Model) doneStoriesHaveCommits(e *Epic) bool {
	for id, st := range e.Stories {
		if st != StoryDone {
			continue
		}
		found := false
		for _, w := range e.Worklog {
			if !w.Correction && w.Story == id && w.State == StoryDone {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
