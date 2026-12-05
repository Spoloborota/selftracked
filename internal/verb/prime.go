package verb

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/telemetry"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// defaultPrimeCap is the fallback when the meta row is somehow absent; the
// seeded value is 20 (§11.1), and config validates edits as positive ints.
const defaultPrimeCap = 20

// primeOutput is the §11.1 stable JSON contract. Field order and JSON tags
// are the contract; the two naming fields (epic goal, story title) are the
// only prose-class payload — nothing else carries free text (INV-469/470).
type primeOutput struct {
	// Instance is the §11.1 tracker identity (amendment
	// `a-tracker-carries-a-name`): 12 hex characters, the leading 48 bits
	// of SHA-256(salt || physically-resolved path). FIRST field of the
	// payload — the subject of a payload belongs before its predicates.
	// Omitted (never downgraded to an unsalted form) when the path cannot
	// be resolved or the salt cannot be read or created; consumers treat
	// it as optional.
	Instance string `json:"instance,omitempty"`

	EpicsActive  []activeEpic `json:"epics_active"`
	EpicsPaused  []string     `json:"epics_paused"`
	EpicsBacklog []string     `json:"epics_backlog"`
	Ready        []string     `json:"ready"`
	Triage       []string     `json:"triage"`
	InReview     []string     `json:"in_review"`
	Stale        []string     `json:"stale"`
	SprintGoals  []sprintGoal `json:"sprint_goals"`
	Notices      []notice     `json:"notices"`
	Totals       primeTotals  `json:"totals"`

	DumpDivergence bool `json:"dump_divergence"`
	// SafeLoad names the ref holding this database's own dump when the
	// tracker has diverged (§8.4's safe-load test, amendment
	// `a-divergence-names-the-safe-load`): `load --force` then loses
	// nothing. Absent otherwise.
	SafeLoad                asciiRef `json:"safe_load,omitempty"`
	DumpRequiresNewerBinary bool     `json:"dump_requires_newer_binary"`
	// dumpSince is the tracked header's `since` release (§8.1), read beside
	// DumpRequiresNewerBinary for the digest's upgrade line alone: the JSON
	// contract is untouched (amendment
	// schema-migration-is-honest-and-self-describing).
	dumpSince   string
	dumpVersion int
	// dumpLoadable is whether `load` would accept the tracked dump as it
	// stands, read beside SafeLoad for the digest's sentence alone.
	dumpLoadable bool
	// dumpMissing is §8.4's missing-tracked-dump arm — no tracked dump beside
	// a sidecar — read for the digest's message alone.
	dumpMissing bool
	// staleUnread is whether git could not answer the staleness scan, so
	// Totals.Stale is no measurement — read for the journal's record alone.
	staleUnread bool
}

// activeEpic is one ACTIVE epic. criteria_unmet is a count, never criterion
// text (INV-458).
type activeEpic struct {
	Slug          string      `json:"slug"`
	Goal          string      `json:"goal"`
	Stories       epicStories `json:"stories"`
	CriteriaUnmet int         `json:"criteria_unmet"`
}

// epicStories tallies a single epic's stories: done/in_progress/planned as
// counts, ready/blocked as story-id lists (the attention-worthy ones).
// Uncapped — bounded by the epic's own story count (INV-458/468).
//
// `planned` joined the tally with amendment
// `prime-names-an-epic-that-cannot-receive-work`: without it an epic holding
// three PLANNED stories and an epic holding none render identically, and the
// ABSENCE of a no-workable-story notice becomes the only way to tell them
// apart — a contract whose signal is a field's silence.
//
// `next` joined the tally with amendment
// `the-loop-picks-the-story-prime-names`: the tally said how many stories
// sat in each status and never which one the agent should work on, while
// rules.StoryToOffer already computed exactly that for `worklog add` alone.
// It reads LAST because the counts and lists describe the epic's
// population and `next` is the pick over that population.
type epicStories struct {
	Done       int      `json:"done"`
	InProgress int      `json:"in_progress"`
	Planned    int      `json:"planned"`
	Ready      []string `json:"ready"`
	Blocked    []string `json:"blocked"`
	// Next is the ONE story rules.StoryToOffer returns for this epic, and
	// a POINTER because `omitempty` yields an absent key for a struct only
	// through one. ABSENT — never null, never empty — exactly when that
	// epic carries a no-workable-story notice in the same payload: both
	// are built from NonTerminalStoryStatuses(), so the field and the
	// notice are two renderings of one predicate.
	Next *storyRef `json:"next,omitempty"`
}

// storyRef names one story by identifier and status and carries NO title:
// a title would be a third naming field, and §11.1 admits exactly two (the
// epic goal and the story title in sprint_goals[]). Both keys are closed
// classes — the id is schema-shaped `S[0-9]*`, clipped at StoryIDMax like
// every other id in the payload, and the status is one of the six
// schema-pinned tokens — so neither is prose (INV-469).
type storyRef struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// sprintGoal is one IN-PROGRESS story: the (epic, story, title) tuple, one of
// the contract's two naming fields (INV-465/469).
type sprintGoal struct {
	Epic  string `json:"epic"`
	Story string `json:"story"`
	Title string `json:"title"`
}

// noticeNoWorkableStory is v0's ONLY notice code (§11.1): an ACTIVE epic
// with no story in a non-terminal status, so work can be recorded nowhere
// under it. The predicate is rules.EpicsWithoutWorkableStory — the same one
// §7's R10 trigger (a) reads, never a second copy of the story-status
// vocabulary.
const noticeNoWorkableStory = "no-workable-story"

// notice is one condition prime STATES rather than leaves to be inferred
// from a counter: a fixed code token plus the identifier it is about. It is
// a typed enumeration, NOT prose — so §11.1's rule that the epic goal and
// the story title are the contract's only prose-class payload holds
// unchanged (INV-469).
//
// The condition is stated, not enforced: no verb requires the agent to act
// on it, and the interactive protocol that puts the choice to the owner is
// deliberately v0.1.
type notice struct {
	Code string `json:"code"`
	Epic string `json:"epic"`
}

// primeTotals is the full count of every capped list plus parked — the one
// authoritative representation of parked, no separate scalar (INV-461).
type primeTotals struct {
	Ready        int `json:"ready"`
	Triage       int `json:"triage"`
	InReview     int `json:"in_review"`
	Stale        int `json:"stale"`
	EpicsPaused  int `json:"epics_paused"`
	EpicsBacklog int `json:"epics_backlog"`
	Parked       int `json:"parked"`
	// ReadyInactiveEpics counts the ready tasks whose epic is not ACTIVE
	// (amendment ready-names-an-epic-that-is-not-active, #389): they are in
	// Ready, and the working loop picks from active epics first.
	ReadyInactiveEpics int `json:"ready_in_inactive_epics"`
}

// PrimeVerb returns §6.2/§11.1's `prime`: the session-start read that reports
// the whole active surface as one stable JSON object. prime's own body is
// read-only — its divergence report never writes the DB or the dump
// (INV-361) — and the dispatcher's §8.6 gate before it refuses an older
// schema rather than migrating it (amendment
// a-schema-bump-is-an-explicit-act): only `migrate` migrates.
func PrimeVerb() cli.Verb {
	return cli.Verb{Name: "prime", Subs: []cli.Sub{{
		Arity: 0,
		Usage: "prime [--json]",
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return primeRun(e)
		},
		Help: helpPrime,
	}}}
}

func primeRun(e *cli.Env) error {
	ctx := context.Background()
	var out primeOutput
	err := Read(ctx, func(ctx context.Context, db *sql.DB) error {
		return buildPrime(ctx, db, &out)
	})
	if err != nil {
		return err
	}
	// The identity is computed only once the tracker in the working
	// directory answered — creating the salt on first use is §6.1's one
	// named read-verb exception, scoped to prime alone. A failed
	// computation omits the field (§11.1); it never sinks prime.
	if id, ok := instance.Digest(instanceDir); ok {
		out.Instance = id
	}
	// The two fields §6.1's `state` group cannot take from a connection and
	// gives prime alone: the staleness scan shells out to git, and the
	// divergence check reads the tracked dump. prime has already paid for
	// both here, so the snapshot the pipeline published is completed from
	// the payload rather than re-derived. A scan git could not answer counted
	// nothing, so the record then carries no stale count.
	if snap, _ := telemetry.Published(); snap != nil {
		if !out.staleUnread {
			stale := out.Totals.Stale
			snap.Stale = &stale
		}
		diverged := out.DumpDivergence
		snap.Divergence = &diverged
	}
	if e.JSON {
		return printJSON(e, out)
	}
	printPrimeDigest(e, &out)
	return nil
}

// buildPrime assembles the whole contract on one read-only connection.
func buildPrime(ctx context.Context, db *sql.DB, out *primeOutput) error {
	capN := primeCap(ctx, db)
	steps := []func(context.Context, *sql.DB, *primeOutput, int) error{
		fillActiveEpics, fillEpicLists, fillTaskLists, fillStale, fillSprintGoals,
		fillNotices, fillDivergence,
	}
	for _, step := range steps {
		if err := step(ctx, db, out, capN); err != nil {
			return err
		}
	}
	// Never-nil slices: an empty contract list marshals as [], not null, so
	// the JSON shape is stable for consumers (INV-458–460).
	ensureEmpty(out)
	return nil
}

// primeCap reads the validated prime_cap meta row, falling back to the
// seeded default if it is somehow unreadable (a read verb never fails on a
// missing config knob).
func primeCap(ctx context.Context, db *sql.DB) int {
	var v string
	if err := db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = 'prime_cap'`).Scan(&v); err != nil {
		return defaultPrimeCap
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return defaultPrimeCap
	}
	return n
}

// fillActiveEpics lists ACTIVE epics (slug ASC, uncapped) with their story
// tallies and unmet-criteria count.
func fillActiveEpics(ctx context.Context, db *sql.DB, out *primeOutput, _ int) error {
	rows, err := db.QueryContext(ctx,
		`SELECT slug, goal FROM epics WHERE status = ? ORDER BY slug`, epicActive)
	if err != nil {
		return fmt.Errorf("prime: active epics: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var slugs []string
	goals := map[string]string{}
	for rows.Next() {
		var slug, goal string
		if err := rows.Scan(&slug, &goal); err != nil {
			return fmt.Errorf("prime: active epics: %w", err)
		}
		slugs = append(slugs, slug)
		goals[slug] = goal
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("prime: active epics: %w", err)
	}
	for _, slug := range slugs {
		st, err := epicStoryTally(ctx, db, slug)
		if err != nil {
			return err
		}
		unmet, err := epicUnmetCount(ctx, db, slug)
		if err != nil {
			return err
		}
		// The pick reads last inside stories{}: the tally's counts and
		// lists describe the epic's population, `next` is the pick over it.
		st.Next, err = epicNextStory(ctx, db, slug)
		if err != nil {
			return err
		}
		// §11.1's render bound. Every query above ran on the RAW slug — the
		// clip is the payload's, never the lookup's — and a §4-legal value
		// passes through it unaltered, so `epics_active[].slug` still
		// round-trips back into `epic show`.
		out.EpicsActive = append(out.EpicsActive, activeEpic{
			Slug:          textrules.Clip(slug, textrules.SlugMax),
			Goal:          textrules.Clip(goals[slug], textrules.ProseMax),
			Stories:       st,
			CriteriaUnmet: unmet,
		})
	}
	return nil
}

// epicStoryTally counts an epic's done/in_progress/planned stories and lists
// its ready/blocked story ids (id ASC). DISSOLVED is counted nowhere, as
// before: a dissolved story is not a story the epic still holds.
func epicStoryTally(ctx context.Context, db *sql.DB, slug string) (epicStories, error) {
	st := epicStories{Ready: []string{}, Blocked: []string{}}
	rows, err := db.QueryContext(ctx,
		`SELECT id, status FROM stories WHERE epic = ? ORDER BY id`, slug)
	if err != nil {
		return st, fmt.Errorf("prime: story tally: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, status string
		if err := rows.Scan(&id, &status); err != nil {
			return st, fmt.Errorf("prime: story tally: %w", err)
		}
		switch status {
		case storyDone:
			st.Done++
		case storyInProgress:
			st.InProgress++
		case storyPlanned:
			st.Planned++
		case storyReady:
			st.Ready = append(st.Ready, textrules.Clip(id, textrules.StoryIDMax))
		case storyBlocked:
			st.Blocked = append(st.Blocked, textrules.Clip(id, textrules.StoryIDMax))
		}
	}
	if err := rows.Err(); err != nil {
		return st, fmt.Errorf("prime: story tally: %w", err)
	}
	return st, nil
}

// epicNextStory returns the pick for one epic, or nil when the epic has no
// workable story — the state rules.EpicsWithoutWorkableStory reports as a
// notice, both being built from the same NonTerminalStoryStatuses() slice.
//
// The pick has ONE definition, in internal/rules, shared with `worklog add`'s
// refusals: prime is its second reader and never a second implementation.
// The id is clipped exactly as the ids in ready[] and blocked[] are — one
// bound, one behaviour — and the status needs none, being one of the six
// schema-pinned tokens.
func epicNextStory(ctx context.Context, db *sql.DB, slug string) (*storyRef, error) {
	offer, ok, err := rules.StoryToOffer(ctx, db, slug)
	if err != nil {
		return nil, fmt.Errorf("prime: story to offer: %w", err)
	}
	if !ok {
		return nil, nil //nolint:nilnil // absent is the answer: `next` is omitted, never null
	}
	return &storyRef{
		ID:     textrules.Clip(offer.ID, textrules.StoryIDMax),
		Status: offer.Status,
	}, nil
}

func epicUnmetCount(ctx context.Context, db *sql.DB, slug string) (int, error) {
	var n int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM epic_criteria WHERE epic = ? AND met = 0`, slug).Scan(&n); err != nil {
		return 0, fmt.Errorf("prime: unmet criteria: %w", err)
	}
	return n, nil
}

// fillEpicLists fills the slug-only paused/backlog epic lists (slug ASC,
// capped) and their totals.
func fillEpicLists(ctx context.Context, db *sql.DB, out *primeOutput, capN int) error {
	paused, nPaused, err := cappedSlugs(ctx, db, epicPaused, capN)
	if err != nil {
		return err
	}
	backlog, nBacklog, err := cappedSlugs(ctx, db, epicBacklog, capN)
	if err != nil {
		return err
	}
	out.EpicsPaused, out.Totals.EpicsPaused = paused, nPaused
	out.EpicsBacklog, out.Totals.EpicsBacklog = backlog, nBacklog
	return nil
}

// cappedSlugs reads the capped list and its uncapped total from ONE
// statement: the window count is evaluated over every matching row before
// LIMIT truncates, so the pair cannot tear between two read transactions.
func cappedSlugs(ctx context.Context, db *sql.DB, status string, capN int) ([]string, int, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT slug, COUNT(*) OVER () FROM epics WHERE status = ? ORDER BY slug LIMIT ?`, status, capN)
	if err != nil {
		return nil, 0, fmt.Errorf("prime: epic list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var slugs []string
	var total int
	for rows.Next() {
		var s string
		if err := rows.Scan(&s, &total); err != nil {
			return nil, 0, fmt.Errorf("prime: epic list: %w", err)
		}
		slugs = append(slugs, textrules.Clip(s, textrules.SlugMax))
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("prime: epic list: %w", err)
	}
	return slugs, total, nil
}

// fillTaskLists fills ready[] (from v_ready, honoring blocking deps),
// triage[] (NEEDS-TRIAGE), in_review[] (IN-REVIEW), each id ASC and capped,
// plus the parked total. Entries are task refs ("#NN") — identifiers, no prose.
//
// The triage half excludes PARKED tasks, both in the list and in the total
// (task #97). §6.2's `park` row states the exclusion as a pair — "parked
// tasks leave `ready` AND the `prime` triage queue but keep their status" —
// and only the `ready` half was implemented, `v_ready` carrying it. A
// deferred task therefore stayed in the queue the refinement loop drains,
// so the loop's stop condition was unreachable in exactly the state parking
// exists to produce. `in_review` is deliberately NOT filtered: the sentence
// names two lists, and a task awaiting the owner's verdict is not deferred
// by anyone here.
//
// The predicate is an EMPTY `parked`, the same emptiness test the parked
// total below reads in the negative — the column is NOT NULL with an empty
// default, so "not parked" is one value and not a NULL case.
func fillTaskLists(ctx context.Context, db *sql.DB, out *primeOutput, capN int) error {
	ready, nReady, err := cappedTaskRefs(ctx, db,
		`SELECT id, COUNT(*) OVER () FROM v_ready ORDER BY id`, capN)
	if err != nil {
		return err
	}
	triage, nTriage, err := cappedTaskRefs(ctx, db,
		`SELECT id, COUNT(*) OVER () FROM tasks WHERE status = 'NEEDS-TRIAGE' AND parked = '' ORDER BY id`, capN)
	if err != nil {
		return err
	}
	inReview, nInReview, err := cappedTaskRefs(ctx, db,
		`SELECT id, COUNT(*) OVER () FROM tasks WHERE status = 'IN-REVIEW' ORDER BY id`, capN)
	if err != nil {
		return err
	}
	out.Ready, out.Totals.Ready = ready, nReady
	out.Triage, out.Totals.Triage = triage, nTriage
	out.InReview, out.Totals.InReview = inReview, nInReview
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM v_ready r JOIN epics e ON e.slug = r.epic
		WHERE e.status <> 'ACTIVE'`).Scan(&out.Totals.ReadyInactiveEpics); err != nil {
		return fmt.Errorf("prime: ready in inactive epics: %w", err)
	}

	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tasks WHERE parked <> ''`).Scan(&out.Totals.Parked); err != nil {
		return fmt.Errorf("prime: parked count: %w", err)
	}
	return nil
}

// cappedTaskRefs runs listQ — which must select the id and a `COUNT(*) OVER
// ()` total, ordered id ASC — with a LIMIT. List and total come from that one
// statement, so the pair cannot tear between two read transactions.
func cappedTaskRefs(ctx context.Context, db *sql.DB, listQ string, capN int) ([]string, int, error) {
	rows, err := db.QueryContext(ctx, listQ+` LIMIT ?`, capN)
	if err != nil {
		return nil, 0, fmt.Errorf("prime: task list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var refs []string
	var total int
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id, &total); err != nil {
			return nil, 0, fmt.Errorf("prime: task list: %w", err)
		}
		refs = append(refs, ref.TaskRef(id))
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("prime: task list: %w", err)
	}
	return refs, total, nil
}

// fillStale fills stale[] (path ASC, capped): git-changed files intersected
// with active non-ephemeral artifact links — the same set the `stale` verb
// reports. Unlike `stale` (whose whole job is that list, so it refuses when
// git cannot answer), stale here is one advisory field of a broad
// session-start surface: a git failure (unborn HEAD, not a repo) degrades to
// an empty list rather than sinking the whole contract, which must stay
// emittable whenever the DB is readable (§11.1's healthy branch).
func fillStale(ctx context.Context, db *sql.DB, out *primeOutput, capN int) error {
	changed, err := gitChanged(ctx, "")
	if err != nil {
		out.Stale, out.staleUnread = []string{}, true
		return nil //nolint:nilerr // an advisory field degrades, it does not sink prime
	}
	linked, err := activeArtifactPaths(ctx, db)
	if err != nil {
		return err
	}
	var stale []string
	for p := range changed {
		if linked[p] {
			stale = append(stale, textrules.Clip(p, textrules.RelpathMax))
		}
	}
	sort.Strings(stale) // path ASC (INV-467)
	out.Totals.Stale = len(stale)
	if len(stale) > capN {
		stale = stale[:capN]
	}
	out.Stale = stale
	return nil
}

// fillSprintGoals fills sprint_goals[] — every IN-PROGRESS story, uncapped
// (bounded by WIP=1 per epic), epic then story ASC.
func fillSprintGoals(ctx context.Context, db *sql.DB, out *primeOutput, _ int) error {
	rows, err := db.QueryContext(ctx,
		`SELECT epic, id, title FROM stories WHERE status = ? ORDER BY epic, id`, storyInProgress)
	if err != nil {
		return fmt.Errorf("prime: sprint goals: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var g sprintGoal
		if err := rows.Scan(&g.Epic, &g.Story, &g.Title); err != nil {
			return fmt.Errorf("prime: sprint goals: %w", err)
		}
		g.Epic = textrules.Clip(g.Epic, textrules.SlugMax)
		g.Story = textrules.Clip(g.Story, textrules.StoryIDMax)
		g.Title = textrules.Clip(g.Title, textrules.ProseMax)
		out.SprintGoals = append(out.SprintGoals, g)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("prime: sprint goals: %w", err)
	}
	return nil
}

// fillNotices fills notices[] — the §11.1 conditions prime states outright.
// Never capped: it is bounded by the ACTIVE-epic count, like epics_active[]
// itself, and capping it would hide exactly the epics it exists to name
// (§2's "nothing hides").
//
// The one v0 code comes from rules.EpicsWithoutWorkableStory, which is also
// R10's trigger (a). Calling it here rather than re-asking the question in
// SQL is the point of the shared package: two hand-written copies of the
// non-terminal story vocabulary is the drift this surface pair exists to
// avoid.
func fillNotices(ctx context.Context, db *sql.DB, out *primeOutput, _ int) error {
	homeless, err := rules.EpicsWithoutWorkableStory(ctx, db)
	if err != nil {
		return fmt.Errorf("prime: notices: %w", err)
	}
	for _, slug := range homeless {
		out.Notices = append(out.Notices, notice{
			Code: noticeNoWorkableStory, Epic: textrules.Clip(slug, textrules.SlugMax),
		})
	}
	// The contract's order is code ASC, then epic ASC.
	//
	// IN v0 THIS SORT IS WHOLLY UNEXERCISED, and no test can make it fail:
	// there is one code, and rules.EpicsWithoutWorkableStory already ends
	// `ORDER BY e.slug`, so both legs are no-ops on every input reachable
	// today — deleting the whole block leaves the suite green. It is kept
	// because the ordering is the CONTRACT's, not the predicate's: stating
	// it at the emitting site is what stops a second code from being
	// appended into a silently wrong order, and it becomes load-bearing the
	// moment that code exists.
	slices.SortFunc(out.Notices, func(a, b notice) int {
		if c := strings.Compare(a.Code, b.Code); c != 0 {
			return c
		}
		return strings.Compare(a.Epic, b.Epic)
	})
	return nil
}

// fillDivergence sets the two §8-sourced booleans, both read-only:
// dump_divergence (the tracked dump moved under this DB, §8.4) and
// dump_requires_newer_binary (the tracked dump's header schema_version is
// ahead of this binary, §8.6). Neither writes the DB or the dump (INV-361).
func fillDivergence(ctx context.Context, db *sql.DB, out *primeOutput, _ int) error {
	diverged, regen, err := divergenceReport(ctx, db, instanceDir)
	if err != nil {
		return err
	}
	out.DumpDivergence = diverged
	if diverged && regen == nil {
		// One of the two files is missing: the tracked dump exactly when the
		// sidecar reads, since an absent sidecar wins (§8.4).
		_, sidecarErr := os.ReadFile(filepath.Join(instanceDir, hashFile))
		out.dumpMissing = sidecarErr == nil
	}

	out.DumpRequiresNewerBinary = dumpNeedsNewerBinary(instanceDir)
	if out.DumpRequiresNewerBinary {
		out.dumpVersion, _ = dump.TrackedHeaderVersion(instanceDir)
		out.dumpSince = dump.TrackedHeaderSince(instanceDir)
	}
	// A newer dump cannot be loaded by this binary, so no ref makes the
	// load safe; otherwise the test runs only on a divergence.
	if diverged && regen != nil && !out.DumpRequiresNewerBinary {
		out.SafeLoad = asciiRef(safeLoadRef(ctx, regen))
	}
	if out.SafeLoad != "" {
		// An unreadable dump gives no bytes, and the parser refuses those too.
		tracked, _ := load.ReadDumpFile(filepath.Join(instanceDir, dumpFile))
		out.dumpLoadable = loadAccepts(tracked)
	}
	return nil
}

// divergenceReport is §8.4's comparison performed read-only: it never heals
// the sidecar or writes anything. Sidecar healing on crash-residue is every
// write verb's job (divergenceCore in the write pipeline); prime only reports.
// True means the tracked dump differs from both the sidecar hash and this
// DB's serialization — the "someone pulled a new dump.sql" case (§8.4/INV-455).
//
// When it reports a divergence it also returns the regeneration it compared,
// which §8.4's safe-load test reads; it is nil on the missing-file arm.
func divergenceReport(ctx context.Context, db *sql.DB, dir string) (bool, []byte, error) {
	tracked, trackedErr := readTracked(dir)
	sidecar, sidecarErr := os.ReadFile(filepath.Join(dir, hashFile)) //nolint:gosec // fixed .selftracked path
	if sidecarErr != nil || trackedErr != nil {
		// A missing sidecar or tracked dump is a reconcile-first state; the
		// safe read-only report is "divergent" (§8.4's missing-sidecar
		// default). The read errors are the report's DATA, not a run failure.
		//nolint:nilerr // a missing file is a divergent report, not an error
		return true, nil, nil
	}
	sum := sha256.Sum256(tracked)
	if hex.EncodeToString(sum[:]) == strings.TrimSpace(string(sidecar)) {
		return false, nil, nil // tracked dump matches its sidecar: no external change
	}
	// Mismatch: regenerate from the DB (in memory) and compare. Equal ⇒ crash
	// residue (DB and dump agree, only the sidecar is stale) ⇒ not divergent.
	// The regeneration is a verdict composed from the database, so it reads
	// one instant (§3.1): the whole 16-statement pass runs inside one deferred
	// read transaction, opened here and not at the top of the function — the
	// file reads and the hash comparison above touch no database and stay
	// outside the lock.
	tx, err := schema.BeginRead(ctx, db)
	if err != nil {
		return false, nil, fmt.Errorf("prime: divergence report: %w", err)
	}
	atSeam(seamPrimeOpen, tx)
	regen, serr := dump.Serialize(ctx, tx)
	// The read pass is over, so the SHARED lock goes back NOW — before the
	// comparison below, which needs no database, and long before prime writes
	// its first output byte.
	_ = tx.Rollback()
	atSeam(seamPrimeClosed, tx)
	if serr != nil {
		return false, nil, fmt.Errorf("prime: divergence report: %w", serr)
	}
	if string(regen) == string(tracked) {
		return false, nil, nil
	}
	return true, regen, nil // the tracked dump changed under this DB
}

// dumpNeedsNewerBinary reports whether the tracked dump's header is
// ahead of this binary's compiled-in version (§8.6 forward-only,
// surfaced non-fatally at session start). One parser for every reader —
// dump.TrackedHeaderVersion — so prime can never disagree with the gate
// about what counts as a header (an S11 close-review finding: the
// previous local copy skipped the prefix check and the v ≥ 1 guard).
// A missing/unreadable header is not "ahead": false.
func dumpNeedsNewerBinary(dir string) bool {
	v, ok := dump.TrackedHeaderVersion(dir)
	return ok && v > schema.Version
}

// ensureEmpty replaces nil contract slices with empty ones so they marshal as
// [] rather than null — a stable shape for consumers.
func ensureEmpty(out *primeOutput) {
	if out.EpicsActive == nil {
		out.EpicsActive = []activeEpic{}
	}
	if out.EpicsPaused == nil {
		out.EpicsPaused = []string{}
	}
	if out.EpicsBacklog == nil {
		out.EpicsBacklog = []string{}
	}
	if out.Ready == nil {
		out.Ready = []string{}
	}
	if out.Triage == nil {
		out.Triage = []string{}
	}
	if out.InReview == nil {
		out.InReview = []string{}
	}
	if out.Stale == nil {
		out.Stale = []string{}
	}
	if out.SprintGoals == nil {
		out.SprintGoals = []sprintGoal{}
	}
	if out.Notices == nil {
		out.Notices = []notice{}
	}
}

// printPrimeDigest is the human fallback when --json is absent: a terse
// count-oriented summary. The machine contract is the --json form; this is a
// convenience, not part of the stable contract.
//
// The divergence branch is where the terseness yields: the choice it
// announces is irreversible in one direction, so it renders pipeline.go's
// divergenceRecoveries and divergenceSelectingTest themselves rather than a
// second spelling of the recipe that could drift from the refusals.
//
// It renders the payload the fill steps built, so §11.1's render bound
// reaches this channel through them — there is no second, unclipped read of
// the database here, and adding one would reopen the flood on the human side
// alone.
func printPrimeDigest(e *cli.Env, out *primeOutput) {
	// The instance identity is the first token of the first line (§11.1):
	// an agent that reads the state before learning whose state it is has
	// already formed the model the field exists to correct. Absent when
	// the field is omitted — the line then opens with the counter as before.
	prefix := ""
	if out.Instance != "" {
		prefix = out.Instance + " "
	}
	_, _ = fmt.Fprintf(e.Stdout, "%sactive epics: %d\n", prefix, len(out.EpicsActive))
	for _, ep := range out.EpicsActive {
		// The pick is appended AFTER the goal: a token placed before a
		// prose field is read after an arbitrary amount of text, one
		// placed after is read after a clipped one. Both values in the
		// segment are bounded identifiers, and the id is the one the JSON
		// carries — there is no second, unclipped read here. With no
		// workable story the segment is omitted entirely: the
		// no-workable-story sentence below already states that case, and
		// printing "next: —" beside it would say it twice.
		next := ""
		if ep.Stories.Next != nil {
			next = fmt.Sprintf(" → next: %s [%s]", textrules.EscapeInvisible(ep.Stories.Next.ID), ep.Stories.Next.Status)
		}
		_, _ = fmt.Fprintf(e.Stdout, "  %s — %s (unmet criteria: %d)%s\n", textrules.EscapeInvisible(ep.Slug),
			textrules.EscapeInvisible(ep.Goal), ep.CriteriaUnmet, next)
	}
	// Each notice renders as a sentence BEFORE the counter line — the whole
	// point of the field: a bare `sprint goals: 0` reads the same for a
	// healthy epic between two stories as for one nothing can be recorded
	// against.
	for _, n := range out.Notices {
		_, _ = fmt.Fprintln(e.Stdout, noticeSentence(n))
	}
	ready := strconv.Itoa(out.Totals.Ready)
	if n := out.Totals.ReadyInactiveEpics; n > 0 {
		// #389: the count alone hides ready work the loop does not pick first.
		ready += fmt.Sprintf(" (%d in epics not ACTIVE)", n)
	}
	_, _ = fmt.Fprintf(e.Stdout, "sprint goals: %d · ready: %s · triage: %d · in review: %d · stale: %d · parked: %d\n",
		len(out.SprintGoals), ready, out.Totals.Triage, out.Totals.InReview, out.Totals.Stale, out.Totals.Parked)
	// A newer dump first (§8.6): it differs from this database by
	// construction, and both divergence recoveries are refused by this
	// binary, so naming them would send the reader to two refusals.
	if out.DumpRequiresNewerBinary {
		_, _ = fmt.Fprintf(e.Stdout,
			"dump_requires_newer_binary: the tracked dump is schema_version=%d and this strk compiles v%d — %s\n",
			out.dumpVersion, GateVersion, dump.UpgradeInstruction(out.dumpSince))
		if out.DumpDivergence {
			_, _ = fmt.Fprintln(e.Stdout,
				"dump_divergence: the newer dump differs from this database; neither recovery applies — the upgrade reconciles it")
		}
		return
	}
	printDivergence(e, out)
}

// printDivergence renders §8.4's divergence lines: the one recovery when the
// safe-load test settled it, the write refusal's own message when the tracked
// dump is missing, else both recoveries and the selecting test.
func printDivergence(e *cli.Env, out *primeOutput) {
	if out.DumpDivergence && out.SafeLoad != "" {
		_, _ = fmt.Fprintln(e.Stdout,
			"dump_divergence: "+safeLoadSentence(string(out.SafeLoad), "re-run strk prime", out.dumpLoadable))
		return
	}
	if out.dumpMissing {
		_, _ = fmt.Fprintln(e.Stdout, "dump_divergence: "+divergenceDumpMissing)
		return
	}
	if out.DumpDivergence {
		_, _ = fmt.Fprintln(e.Stdout,
			"dump_divergence: stop and reconcile before working — which side is authoritative is a decision, not a command")
		_, _ = fmt.Fprintln(e.Stdout, "  recoveries: "+divergenceRecoveries)
		_, _ = fmt.Fprintln(e.Stdout, "  selecting test: "+divergenceSelectingTest)
	}
}

// noticeSentence renders one notice for the human digest. The sentence lives
// here and not in the JSON on purpose: the digest is explicitly outside the
// stable contract, and the contract carries the typed code so a consumer
// never parses prose. The fallback is not decoration — a code added without
// its sentence must still print its subject rather than vanish from the
// digest.
//
// EVERY interpolated identifier is %q-quoted, matching `worklog add`'s
// refusals. `import` does not apply the kebab-case rule `epic create`
// enforces and `epics.slug` carries no shape CHECK, so a slug can be an
// arbitrary string; dropped raw into a fluent English sentence it reads as
// part of the sentence. Quoting does not sanitize it — it marks where the
// data starts and ends, which is what a reader needs to see.
func noticeSentence(n notice) string {
	switch n.Code {
	case noticeNoWorkableStory:
		return fmt.Sprintf("notice: epic %q has no story that can receive work — "+
			"new work has no home; opening a story is the owner's call", n.Epic)
	default:
		return fmt.Sprintf("notice: %q (epic %q)", n.Code, n.Epic)
	}
}
