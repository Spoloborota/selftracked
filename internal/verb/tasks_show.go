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
// (§6.2, amendment `show-verbs-print-linked-artifacts`), followed by
// ` — NOTE` when the link's note is non-empty and by nothing when it is
// empty (amendment `link-carries-a-note`). The joined link table is aliased
// l in every caller.
const artifactLineSQL = `a.class || CASE WHEN a.scope <> '' THEN '@' || a.scope ELSE '' END
	|| ':' || a.relpath || ' (' || l.role
	|| CASE WHEN a.archived = 1 THEN ', archived' ELSE '' END || ')'
	|| CASE WHEN l.note <> '' THEN ' — ' || l.note ELSE '' END`

func showTask(ctx context.Context, e *cli.Env, db *sql.DB, id int64) error {
	t, err := scanTask(ctx, db, id)
	if err != nil {
		return err
	}
	// The forward artifact lookup (amendment
	// `show-verbs-print-linked-artifacts`): R3's on-disk guarantee needs a
	// reader, or a linked ADR is invisible.
	arts, err := artifactLines(ctx, db, ref.Ref{Kind: ref.Task, Task: id})
	if err != nil {
		return err
	}
	rels, err := taskRelations(ctx, db, id)
	if err != nil {
		return err
	}
	if e.JSON {
		doc := taskShowDoc(t, arts)
		doc[jsonRelationsKey] = rels
		return printJSON(e, doc)
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s %s [%s]", t.renderID, textrules.EscapeInvisible(t.Title), t.Status)
	if t.Epic != "" {
		_, _ = fmt.Fprintf(e.Stdout, " %s%s", epicPrefix, textrules.EscapeInvisible(t.Epic))
	}
	// Beside its epic, in the same token slot (§6.2's landed spellings),
	// escaped: the stories CHECK bounds only the id's prefix.
	if t.story != "" {
		_, _ = fmt.Fprintf(e.Stdout, " story:%s", textrules.EscapeInvisible(t.story))
	}
	// The predicate is the column, not the status: the tasks CHECK in
	// internal/schema/ddl.sql that pairs status DUPLICATE with a non-NULL
	// `dup_of` makes the two one, so testing `dup_of` reports the fact R7
	// watches rather than the status meant to accompany it. A parked
	// DUPLICATE is impossible (the `parked` CHECK), so the order against the
	// token below is unobservable and is fixed here for the code's reader
	// alone.
	if t.dupOf.Valid {
		_, _ = fmt.Fprintf(e.Stdout, " dup-of:%s", ref.TaskRef(t.dupOf.Int64))
	}
	if t.Parked != "" {
		_, _ = fmt.Fprintf(e.Stdout, " parked:%s", textrules.EscapeInvisible(t.Parked))
	}
	if t.Note != "" {
		_, _ = fmt.Fprintf(e.Stdout, "\n  note: %s", textrules.EscapeInvisible(t.Note))
	}
	_, _ = fmt.Fprintln(e.Stdout)
	printRelationLines(e, rels)
	printArtifactLines(e, arts)
	return nil
}

// jsonRelationsKey is the key of a task's relations in `show --json`.
const jsonRelationsKey = "relations"

// relation is one `task_links` edge as `show` prints it (amendment
// `show-prints-the-relations`): the trackers a model knows show what blocks
// a task on the task itself, and `show` read no `task_links` before it.
type relation struct {
	Type    string `json:"type"`
	Task    string `json:"task"`
	Status  string `json:"status"`
	Inbound bool   `json:"inbound"`
	Note    string `json:"note,omitempty"`
}

// taskRelations reads every edge touching the task: its own edges first,
// then the edges other tasks hold to it, each ordered by type and then by
// the other task's id. `relates` is symmetric (§5.6), so as in `rel tree`
// it is never marked inbound: the same edge reads the same from both ends,
// and UNION lists one recorded from both ends once, unless its notes differ.
// Empty slice, never nil, so --json marshals [].
func taskRelations(ctx context.Context, db *sql.DB, id int64) ([]relation, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT l.type, t.id, t.status, 0, l.note FROM task_links l JOIN tasks t ON t.id = l.to_task
		  WHERE l.from_task = ?1
		 UNION
		 SELECT l.type, t.id, t.status, l.type <> 'relates', l.note FROM task_links l JOIN tasks t ON t.id = l.from_task
		  WHERE l.to_task = ?1
		 ORDER BY 4, 1, 2`, id)
	if err != nil {
		return nil, fmt.Errorf("relations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	rels := []relation{}
	for rows.Next() {
		var r relation
		var other int64
		if err := rows.Scan(&r.Type, &other, &r.Status, &r.Inbound, &r.Note); err != nil {
			return nil, fmt.Errorf("relations: %w", err)
		}
		r.Task = ref.TaskRef(other)
		rels = append(rels, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("relations: %w", err)
	}
	return rels, nil
}

// printRelationLines prints one `relations:` line per edge, in the slot and
// form of the `artifacts:` lines that follow: `depends #14 (OPEN) — note`,
// an inbound edge as `depends (inbound) #15 (DONE)`.
func printRelationLines(e *cli.Env, rels []relation) {
	for _, r := range rels {
		dir := ""
		if r.Inbound {
			dir = " (inbound)"
		}
		line := fmt.Sprintf("  relations: %s%s %s (%s)", r.Type, dir, r.Task, r.Status)
		if r.Note != "" {
			line += " — " + textrules.EscapeInvisible(r.Note)
		}
		_, _ = fmt.Fprintln(e.Stdout, line)
	}
}

// taskShowDoc is `show`'s `--json` document for a task.
func taskShowDoc(t taskRow, arts []string) map[string]any {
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
	// Conditional on the same model (amendment `tasks-carry-their-story`):
	// an unattributed task carries no `story` key, so absence reads as
	// absence rather than as an empty attribution.
	if t.story != "" {
		doc[jsonStoryKey] = t.story
	}
	return doc
}

// artifactLines drains the artifacts linked to a task, an epic or a story
// — one reader over the three link tables, so the three `show` arms print
// the same form in the same class → scope → relpath order (§6.2; amendment
// `link-and-show-take-a-story-reference`). Empty slice, never nil, so
// --json marshals [] (the §6.1 posture of epic show's sections).
func artifactLines(ctx context.Context, db *sql.DB, target ref.Ref) ([]string, error) {
	side := sideOf(target)
	rows, err := db.QueryContext(ctx, side.lines, side.keys...)
	if err != nil {
		return nil, fmt.Errorf("artifacts: %w", err)
	}
	lines, err := drainStrings(rows, []string{}, "%s")
	if err != nil {
		return nil, err
	}
	return lines, nil
}

// printArtifactLines prints `show`'s forward artifact lines under the
// `  artifacts:` heading, each through §11.1's text-mode escape: since
// amendment `link-carries-a-note` the line carries the link's stored prose
// note, and the whole line is escaped, its identifier halves riding along,
// as `epic show`'s composed artifact line already is.
func printArtifactLines(e *cli.Env, arts []string) {
	for _, a := range arts {
		_, _ = fmt.Fprintf(e.Stdout, "  artifacts: %s\n", textrules.EscapeInvisible(a))
	}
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
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s [%s] %s\n", textrules.EscapeInvisible(slug), status,
		textrules.EscapeInvisible(goal))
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
	arts, err := artifactLines(ctx, db, ref.Ref{Kind: ref.Epic, Epic: slug})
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
	printArtifactLines(e, arts)
	return nil
}

func showStory(ctx context.Context, e *cli.Env, db *sql.DB, r ref.Ref) error {
	var title, status, dod, blocked string
	err := db.QueryRowContext(ctx,
		`SELECT title, status, dod, blocked FROM stories WHERE epic = ? AND id = ?`,
		r.Epic, r.Story).Scan(&title, &status, &dod, &blocked)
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
	arts, err := artifactLines(ctx, db, r)
	if err != nil {
		return err
	}
	fields := storyFields(dod, blocked)
	if e.JSON {
		doc := map[string]any{
			jsonEpicKey: r.Epic, jsonStoryKey: r.Story, jsonTitleKey: title, jsonStatusKey: status, "episodes": episodes,
		}
		for _, f := range fields {
			doc[f[0]] = f[1]
		}
		// Carried only when the story has a link, the conditional model of
		// the story's other keys (§6.2's landed spellings).
		if len(arts) > 0 {
			doc[jsonArtifactsKey] = arts
		}
		return printJSON(e, doc)
	}
	_, _ = fmt.Fprintf(e.Stdout, "epic:%s/%s [%s] %s\n", textrules.EscapeInvisible(r.Epic),
		textrules.EscapeInvisible(r.Story), status, textrules.EscapeInvisible(title))
	// Above the episodes: that list grows without bound over a story's life,
	// and a field printed after it walks off the screen at exactly the age
	// when the story is worth reading.
	for _, f := range fields {
		_, _ = fmt.Fprintf(e.Stdout, "  %s: %s\n", f[0], textrules.EscapeInvisible(f[1]))
	}
	// Between the fields and the episodes, for the reason the fields sit
	// above them (§6.2).
	printArtifactLines(e, arts)
	for _, ep := range episodes {
		_, _ = fmt.Fprintf(e.Stdout, "  %d %s %s %s %s%s\n", ep.Seq, textrules.EscapeInvisible(ep.Date), ep.State,
			textrules.EscapeInvisible(ep.Commits), textrules.EscapeInvisible(ep.Note), episodeSuffix(ep))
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
	Gate    string `json:"gate,omitempty"`
	Review  string `json:"review,omitempty"`
}

// episodeSuffix renders an episode's gate and review after its note, each
// as ` LABEL: value` and only when non-empty, gate first (§6.2, amendment
// `show-prints-the-gate-and-the-block`): the evidence pointer a story close
// records had no reader before it.
func episodeSuffix(ep storyEpisode) string {
	var b strings.Builder
	for _, f := range [][2]string{{"gate", ep.Gate}, {"review", ep.Review}} {
		if f[1] != "" {
			b.WriteString(" " + f[0] + ": " + textrules.EscapeInvisible(f[1]))
		}
	}
	return b.String()
}

// storyEpisodes drains a story's worklog rows in seq order — stories show
// their episodes (§6.2). Empty slice, never nil, so --json marshals [] (the
// §6.1 posture epic show's sections and the artifact listings already keep;
// task #162 — the #110 fix applied it to artifacts and left this one
// section null).
func storyEpisodes(ctx context.Context, db *sql.DB, r ref.Ref) ([]storyEpisode, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT seq, date, state, commits, note, gate, review FROM worklog
		 WHERE epic = ? AND story = ? ORDER BY seq`, r.Epic, r.Story)
	if err != nil {
		return nil, fmt.Errorf("read episodes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	episodes := []storyEpisode{}
	for rows.Next() {
		var ep storyEpisode
		if err := rows.Scan(&ep.Seq, &ep.Date, &ep.State, &ep.Commits, &ep.Note, &ep.Gate, &ep.Review); err != nil {
			return nil, fmt.Errorf("read episodes: %w", err)
		}
		episodes = append(episodes, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read episodes: %w", err)
	}
	return episodes, nil
}

// storyFields is a story's stored prose fields in the schema's own column
// order — `dod` and `blocked` since schema v3 dropped `consumes`/`produces`
// (amendments `stories-link-their-artifacts`,
// `show-prints-the-gate-and-the-block`) — kept only where non-empty
// (§6.2, amendment
// `show-surfaces-what-the-row-stores`): an absent field prints no line and
// carries no key, so a story with none renders as it did before the
// amendment. The values ride UNCLIPPED — §11.1's render bound sits on the
// channels that render automatically and in aggregate (`prime`, `STATE.md`,
// quoted values), and §11.1 itself names `show` as where this text is
// fetched per entity.
func storyFields(dod, blocked string) [][2]string {
	all := [][2]string{{"dod", dod}, {"blocked", blocked}}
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
	// Reverse lookup: the tasks, epics and stories linked to it (§6.2;
	// amendment `a-story-link-is-read-where-its-siblings-are`).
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
	stories, err := linkedRefs(ctx, db,
		`SELECT 'epic:' || epic || '/' || story, role FROM story_artifacts WHERE artifact = ? ORDER BY epic, story`, id)
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]any{
			jsonArtifactKey: pos0(r), secTasks: tasks, secEpics: epics, secStories: stories,
		})
	}
	// The joined line is escaped whole, as printArtifactLines escapes the
	// forward lines: the epic and story ids are stored values a direct write
	// can carry past every door (§11.1).
	_, _ = fmt.Fprintf(e.Stdout, "%s\n  linked: %s\n", textrules.EscapeInvisible(pos0(r)),
		textrules.EscapeInvisible(strings.Join(slices.Concat(tasks, epics, stories), " ")))
	return nil
}

// linkedRefs drains a (ref, role) reverse-lookup query. Empty slice, never
// nil: §6.1 marshals an empty collection as [], never null, and the three
// keys this reader fills used to print null for an unlinked side.
func linkedRefs(ctx context.Context, db *sql.DB, q string, id int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, q, id)
	if err != nil {
		return nil, fmt.Errorf("reverse lookup: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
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
