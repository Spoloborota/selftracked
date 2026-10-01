package verb

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/ref"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// linkArity: <target> <artifact-ref>.
const linkArity = 2

const (
	evLink      = "link"
	evUnlink    = "unlink"
	evArchive   = "archive"
	evUnarchive = "unarchive"
	roleHome    = "home"
	roleRun     = "run"
	// fieldClass and fieldScope name the two identifier columns every
	// refusal over an artifact or a dictionary token quotes; the doors that
	// bound them and the door that shapes them must name them alike.
	fieldClass = "class"
	fieldScope = "scope"
	// artifactRefArg names the artifact positional in a refusal, the way
	// the usage lines of `link`/`unlink` spell it.
	artifactRefArg = "class[@scope]:relpath"
)

// ArtifactVerbs returns the S5b `link` catalog entry (with its unlink and
// archive/unarchive sub-forms as §6.2 prints them).
func ArtifactVerbs() []cli.Verb {
	return []cli.Verb{linkVerb(), unlinkVerb()}
}

// linkVerb dispatches §6.2's three link forms. The keyword dispatch is
// unambiguous by construction: the §4 grammar cannot produce the bare
// tokens `archive`/`unarchive` (INV-187), so the first positional decides.
func linkVerb() cli.Verb {
	var role, note string
	var force bool
	return cli.Verb{Name: "link", Subs: []cli.Sub{{
		Arity: linkArity,
		Usage: "link <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath> --role R [--note N] | " +
			"link archive|unarchive <artifact-ref> [--force] [--json]",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&role, "role", "", "the link role (closed vocabulary)")
			fs.StringVar(&note, flagNote, "", "free prose about the link")
			fs.BoolVar(&force, "force", false, "archive even a live home")
		},
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			switch pos[0] {
			case evArchive:
				if role != "" || note != "" {
					return refuse("usage", "--role/--note do not apply to link archive")
				}
				return archiveArtifact(e, pos[1], true, force)
			case evUnarchive:
				if role != "" || note != "" || force {
					return refuse("usage", "--role/--note/--force do not apply to link unarchive")
				}
				return archiveArtifact(e, pos[1], false, false)
			}
			if force {
				return refuse("usage", "--force applies only to link archive")
			}
			return linkArtifact(e, pos[0], pos[1], role, note)
		},
		Help: helpLink,
	}}}
}

func unlinkVerb() cli.Verb {
	return cli.Verb{Name: "unlink", Subs: []cli.Sub{{
		Arity: linkArity,
		Usage: "unlink <id|epic:SLUG|epic:SLUG/SID> <class[@scope]:relpath> [--json]",
		Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
			return unlinkArtifact(e, pos[0], pos[1])
		},
		Help: helpUnlink,
	}}}
}

// linkTarget resolves the first positional to a task id, an epic slug or a
// story reference (amendment `link-and-show-take-a-story-reference`).
//
// Both refusals echo the caller's token BOUNDED (#112's discipline, task
// #160), keeping the `%q` each already carried: the token arrives in argv and
// the message is read by another agent. The trailing `%v` of the first is
// `ref.Parse`'s own text, which quotes the offending token a second time and
// is NOT bounded here — that quotation belongs to package `ref`, which every
// reference-taking door shares, and bounding it is a change to that package
// rather than to this one.
func linkTarget(tok string) (ref.Ref, error) {
	r, err := ref.Parse(tok)
	if err != nil {
		// A pointer to a non-file target (a worklog row, a prose section)
		// is a note, not a link — the grammar refusing it is the stated
		// limitation doing its job (INV-133).
		return r, refuseHint("usage", hintRefs, "%q is not a linkable target: %v", bounded(tok), err)
	}
	if r.Kind != ref.Task && r.Kind != ref.Epic && r.Kind != ref.Story {
		return r, refuse("usage", "links attach to tasks, epics or stories; %q is none of them", bounded(tok))
	}
	return r, nil
}

// linkSide is the link table a target's kind writes, as the four
// statements every link door runs against it, each taking the target's key
// first: `task_artifacts`, `epic_artifacts`, or `story_artifacts` for a
// story reference (§5.8; amendment `stories-link-their-artifacts`). The three
// tables share their (artifact, role, note) half, so the doors read and
// write them through this one mapping.
type linkSide struct {
	insert, role, del, lines string
	keys                     []any
}

const (
	taskLinkLines = `SELECT ` + artifactLineSQL + `
		FROM task_artifacts l JOIN artifacts a ON a.id = l.artifact
		WHERE l.task = ? ORDER BY a.class, a.scope, a.relpath`
	epicLinkLines = `SELECT ` + artifactLineSQL + `
		FROM epic_artifacts l JOIN artifacts a ON a.id = l.artifact
		WHERE l.epic = ? ORDER BY a.class, a.scope, a.relpath`
	storyLinkLines = `SELECT ` + artifactLineSQL + `
		FROM story_artifacts l JOIN artifacts a ON a.id = l.artifact
		WHERE l.epic = ? AND l.story = ? ORDER BY a.class, a.scope, a.relpath`
)

func sideOf(target ref.Ref) linkSide {
	switch target.Kind {
	case ref.Epic:
		return linkSide{
			insert: `INSERT INTO epic_artifacts (epic, artifact, role, note) VALUES (?, ?, ?, ?)`,
			role:   `SELECT role FROM epic_artifacts WHERE epic = ? AND artifact = ?`,
			del:    `DELETE FROM epic_artifacts WHERE epic = ? AND artifact = ?`,
			lines:  epicLinkLines,
			keys:   []any{target.Epic},
		}
	case ref.Story:
		return linkSide{
			insert: `INSERT INTO story_artifacts (epic, story, artifact, role, note) VALUES (?, ?, ?, ?, ?)`,
			role:   `SELECT role FROM story_artifacts WHERE epic = ? AND story = ? AND artifact = ?`,
			del:    `DELETE FROM story_artifacts WHERE epic = ? AND story = ? AND artifact = ?`,
			lines:  storyLinkLines,
			keys:   []any{target.Epic, target.Story},
		}
	case ref.Task, ref.Artifact:
		// An artifact reference never reaches here: linkTarget refuses it.
	}
	return linkSide{
		insert: `INSERT INTO task_artifacts (task, artifact, role, note) VALUES (?, ?, ?, ?)`,
		role:   `SELECT role FROM task_artifacts WHERE task = ? AND artifact = ?`,
		del:    `DELETE FROM task_artifacts WHERE task = ? AND artifact = ?`,
		lines:  taskLinkLines,
		keys:   []any{target.Task},
	}
}

// keyArgs is the side's key followed by extra arguments, in placeholder
// order.
func (s linkSide) keyArgs(extra ...any) []any {
	return append(slices.Clone(s.keys), extra...)
}

// artifactRef parses the `class[@scope]:relpath` positional every artifact
// verb takes.
//
// §8.1's control-character gate runs FIRST, ahead of the §4 grammar and with
// its own code (task #105): `link` writes this token's relpath verbatim into
// `artifacts.relpath` and into the events entity, and a newline there splits
// the dump row — after which `load --force` refuses the tracked dump (exit 2)
// and R1 stays red, since the artifacts table carries a no-delete trigger and
// no verb rewrites a relpath. Gating the whole token screens the class and
// scope halves with it, and the sibling doors (`unlink`, `link
// archive|unarchive`) inherit the screen from the one parse.
func artifactRef(tok string) (ref.Ref, error) {
	if err := validateText(artifactRefArg, tok); err != nil {
		return ref.Ref{}, err
	}
	r, err := ref.Parse(tok)
	if err != nil || r.Kind != ref.Artifact {
		return r, refuseHint("usage", hintRefs, "%q is not a class[@scope]:relpath artifact reference", bounded(tok))
	}
	if err := artifactBounds(r); err != nil {
		return ref.Ref{}, err
	}
	return r, nil
}

// artifactBounds applies §4's rune bounds to the three identifier columns
// this door writes. The grammar is package ref's and the size is §4's; below
// this door nothing re-checks either, the artifacts table carrying a
// no-delete trigger and no verb rewriting a relpath.
func artifactBounds(r ref.Ref) error {
	for _, f := range []struct {
		what  string
		value string
		max   int
	}{
		{fieldClass, r.Class, textrules.ClassMax},
		{fieldScope, r.Scope, textrules.ScopeMax},
		{"relpath", r.Rel, textrules.RelpathMax},
	} {
		if !textrules.InBounds(f.value, f.max) {
			return refuse("usage", "the %s %q is %d runes; §4 bounds it to %d",
				f.what, bounded(f.value), textrules.RuneLen(f.value), f.max)
		}
	}
	return nil
}

// refusedGlyphs is §11.1's escaped set, exactly: the two glyphs the STATE.md
// sink backslash-escapes on their way into prose. It names the sink's set and
// not any one door's columns, which is why both doors that write those columns
// read it — the artifact door here, and the two dictionary doors through
// refusedClassScope in dict.go.
const refusedGlyphs = "<&"

// refuseArtifactGlyphs applies §4's glyph refusal to the three identifier
// columns the artifact door writes, in artifactBounds's own field order and
// with its code, its bounded echo and its field naming. The set is
// deliberately no wider here — a relpath is a filesystem path, and an
// allowed-character set tight enough to exclude markup would refuse lawful
// filenames.
//
// It is called through creatingArtifactRef alone — by the two doors that
// CREATE an artifacts row, `link` and `create --home` — and deliberately NOT
// from artifactBounds. That function is reached
// through artifactRef, hence also from unlinkArtifact and archiveArtifact,
// and in those two the parse runs before lookupArtifactID resolves the row;
// there is no numeric-id alternative for the artifact positional. A refusal
// seated there would therefore make a row that already carries a glyph —
// written before this rule, or seated by §8.5's loader — permanently
// unremovable and unarchivable. Removing such a row by its own token is the
// repair path this placement keeps open.
func refuseArtifactGlyphs(r ref.Ref) error {
	for _, f := range []struct {
		what  string
		value string
	}{
		{fieldClass, r.Class},
		{fieldScope, r.Scope},
		{"relpath", r.Rel},
	} {
		if i := strings.IndexAny(f.value, refusedGlyphs); i >= 0 {
			return refuse("usage", "the %s %q contains %q; §4 refuses < and & in an artifact class, scope and relpath",
				f.what, bounded(f.value), string(f.value[i]))
		}
	}
	return nil
}

// creatingArtifactRef parses the artifact reference of a door that may
// CREATE the artifacts row: artifactRef's screen, then the glyph refusal the
// resolving doors are deliberately left without. `link` and `create --home`
// share it, so the second door's argv refusals are the first's, in its order
// (§6.2's `create` row).
func creatingArtifactRef(tok string) (ref.Ref, error) {
	art, err := artifactRef(tok)
	if err != nil {
		return ref.Ref{}, err
	}
	if err := refuseArtifactGlyphs(art); err != nil {
		return ref.Ref{}, err
	}
	return art, nil
}

func linkArtifact(e *cli.Env, targetTok, artTok, role, note string) error {
	target, err := linkTarget(targetTok)
	if err != nil {
		return err
	}
	art, err := creatingArtifactRef(artTok)
	if err != nil {
		return err
	}
	// Bare `== ""`, deliberately (task #163): `--role` is not free text but a
	// CLOSED vocabulary, and checkLinkRole answers for every value that is
	// not one of its members — a whitespace-only role is refused there, by
	// the message that names the vocabulary, which is the answer the caller
	// needs. A trimmed predicate here would only change which of two
	// refusals arrives first.
	if role == "" {
		return refuse("usage", "link requires --role from the closed vocabulary")
	}
	// The note is free prose with no vocabulary, so the role's model above
	// does not apply: empty is lawful (the absent-flag sentinel), and only
	// §8.1's text rules and the given-but-blank refusal screen it (amendments
	// `link-carries-a-note`, `a-given-flag-carries-text`).
	if err := validateText(flagNoteArg, note); err != nil {
		return err
	}
	if err := refuseBlankGiven("link", flagNoteArg, note); err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		return insertLink(context.Background(), tx, target, art, role, note)
	})
	if err != nil {
		return err
	}
	if e.JSON {
		// The target is echoed as the caller TYPED it, the way the text line
		// does: `#7` and `7` name one task and this document says which
		// spelling arrived.
		return printJSON(e, map[string]string{
			jsonTargetKey: targetTok, jsonArtifactKey: pos0(art), "role": role, jsonActionKey: evLink,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "linked %s %s (%s)\n", targetTok, pos0(art), role)
	return nil
}

// insertLink seats one target→artifact link, with the class's own refusals
// composed ahead of the INSERT rather than left to the constraints (§6.1,
// task #113): the role vocabulary, the absent side, then the pair that
// already exists.
//
// All three sit BELOW ensureArtifact, where the single INSERT used to raise
// them. The order is what keeps the §6.1 codes as they were: a call that is
// wrong in two ways at once — an unregistered class AND an out-of-vocabulary
// role — met the artifact door first and answered `not-found`, and it still
// does. Among the three themselves the order is free, all being `constraint`.
//
// The note is written to the link row always and handed to ensureArtifact,
// which seats it on the artifacts row only when this call creates that row
// (amendment `link-carries-a-note`). The event detail does not carry it.
func insertLink(ctx context.Context, tx *sql.Tx, target, art ref.Ref, role, note string) ([]Event, error) {
	artID, err := ensureArtifact(ctx, tx, art, note)
	if err != nil {
		return nil, err
	}
	if err := checkLinkRole(role); err != nil {
		return nil, err
	}
	entity, err := linkEntity(ctx, tx, target, art)
	if err != nil {
		return nil, err
	}
	if err := refuseExistingLink(ctx, tx, target, artID, entity, art); err != nil {
		return nil, err
	}
	side := sideOf(target)
	if _, err := tx.ExecContext(ctx, side.insert, side.keyArgs(artID, role, note)...); err != nil {
		return nil, err //nolint:wrapcheck // the schema stays the backstop for every other writer
	}
	return []Event{{Entity: entity, Event: evLink, Detail: role + " " + pos0(art)}}, nil
}

// linkRoles is the closed role vocabulary the `task_artifacts`,
// `epic_artifacts` and `story_artifacts` CHECKs hold (§5.8). It is restated
// here so a refusal can NAME it: the CHECK's own abort echoes the DDL
// predicate's source text — newlines and indentation included — and never
// says which role was passed.
// TestLinkRolesMatchTheSchema keeps the restatement honest against ddl.sql.
var linkRoles = []string{
	roleHome, "origin-research", "evidence", "grounding", "decision-package",
	"adr", "workdir", "output", "report", roleRun,
}

// checkLinkRole refuses a role outside §5.8's vocabulary, naming the role and
// the vocabulary it is outside of (§6.1 composed constraint refusal, task
// #113). The caller's token is bounded and quoted: it is echoed into a
// diagnostic an agent reads, so an arbitrary payload must not re-render the
// line (the discipline `refuseIdentifier` already applies).
//
// It reads no row, so it could run anywhere; it runs where insertLink puts
// it because the ORDER of the door's refusals is a §6.1 code contract. The
// CHECK remains the backstop for the `load` door and for any other writer.
func checkLinkRole(role string) error {
	if slices.Contains(linkRoles, role) {
		return nil
	}
	return refuseConstraint("role %q is not one of the link roles: %s",
		bounded(role), strings.Join(linkRoles, ", "))
}

// linkEntity resolves the link target to the §4 entity token its events row
// carries, refusing when the row is absent. The foreign keys on
// `task_artifacts`/`epic_artifacts` abort with a text naming neither side, so
// the door names which side is missing and what it was to be linked to (§6.1
// composed constraint refusal, task #113).
//
// The lookup is race-free where it stands: the pipeline holds the instance
// EXCLUSIVE for the whole transaction (§6.1), so no writer can drop the row
// between this SELECT and the INSERT. The foreign keys stay the backstop.
//
// The caller-supplied halves of the message are BOUNDED, `refuseIdentifier`'s
// reasoning: an unresolvable reference is exactly the case an arbitrary
// payload arrives on, and a diagnostic an agent reads must not become the
// payload. A task reference needs no bound — it is rendered from an int64.
//
// A story reference naming no story is `not-found`, with the message every
// other door resolving a story reference gives (§6.2's `link` row). The
// task and epic sides keep the `constraint` code: it is the foreign-key
// abort's, which §6.1 froze when it obliged the message to be composed, and
// a new reference kind has no frozen code to keep.
func linkEntity(ctx context.Context, tx *sql.Tx, target, art ref.Ref) (string, error) {
	if target.Kind == ref.Story {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM stories WHERE epic = ? AND id = ?`,
			target.Epic, target.Story).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return "", refuse("not-found", "no story %s in epic %q", bounded(target.Story), bounded(target.Epic))
		}
		if err != nil {
			return "", fmt.Errorf("resolve story: %w", err)
		}
		return storyEntity(target.Epic, target.Story), nil
	}
	if target.Kind == ref.Task {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM tasks WHERE id = ?`, target.Task).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return "", refuseConstraint("no task %s to link %s to",
				ref.TaskRef(target.Task), bounded(pos0(art)))
		}
		if err != nil {
			return "", fmt.Errorf("resolve task: %w", err)
		}
		return ref.TaskRef(target.Task), nil
	}
	exists, err := epicExists(ctx, tx, target.Epic)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", refuseConstraint("no epic %q to link %s to",
			bounded(target.Epic), bounded(pos0(art)))
	}
	return epicPrefix + target.Epic, nil
}

// refuseExistingLink refuses a second link between the same pair, naming the
// pair and the role the link already carries (§6.1 composed constraint
// refusal, task #113). The composite PRIMARY KEY it anticipates aborts as
// `UNIQUE constraint failed: task_artifacts.task, task_artifacts.artifact`,
// which names neither entity and — the part that costs the operator a query —
// not the incumbent role, so a re-link under a DIFFERENT role reads exactly
// like a repeat of the same one.
//
// `link` inserts, it never rewrites: changing a role is `unlink` then `link`,
// and the refusal says so. Race-free for the reason linkEntity is, with the
// PRIMARY KEY as the backstop.
func refuseExistingLink(ctx context.Context, tx *sql.Tx, target ref.Ref, artID int64,
	entity string, art ref.Ref,
) error {
	side := sideOf(target)
	var have string
	err := tx.QueryRowContext(ctx, side.role, side.keyArgs(artID)...).Scan(&have)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("resolve link: %w", err)
	}
	return refuseConstraint("%s is already linked to %s with role %q; unlink the pair to link it under another role",
		bounded(entity), bounded(pos0(art)), have)
}

// ensureArtifact resolves or creates the artifacts row, enforcing the
// §6.2 containment and existence rules. note is written only by the INSERT
// that creates the row: an artifact already registered keeps the note it has,
// so a later link from another task cannot rewrite the first caller's prose
// (amendment `link-carries-a-note`).
func ensureArtifact(ctx context.Context, tx *sql.Tx, art ref.Ref, note string) (int64, error) {
	var root string
	var ephemeral int64
	err := tx.QueryRowContext(ctx,
		`SELECT root, ephemeral FROM path_dictionary WHERE class = ? AND scope = ?`,
		art.Class, art.Scope).Scan(&root, &ephemeral)
	if errors.Is(err, sql.ErrNoRows) {
		// Both halves bounded, the quoting unchanged (task #160): a class and
		// a scope nobody registered are exactly the values an arbitrary
		// payload arrives on.
		return 0, refuse("not-found", "no registered root for class %q scope %q; run strk paths set",
			bounded(art.Class), bounded(art.Scope))
	}
	if err != nil {
		return 0, fmt.Errorf("resolve root: %w", err)
	}
	clean, err := containedPath(art, root, ephemeral)
	if err != nil {
		return 0, err
	}
	var id int64
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM artifacts WHERE class = ? AND scope = ? AND relpath = ?`,
		art.Class, art.Scope, clean).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("resolve artifact: %w", err)
	}
	err = tx.QueryRowContext(ctx,
		`INSERT INTO artifacts (class, scope, relpath, note) VALUES (?, ?, ?, ?) RETURNING id`,
		art.Class, art.Scope, clean, note).Scan(&id)
	if err != nil {
		return 0, err //nolint:wrapcheck // constraint codes ride to the mapper
	}
	return id, nil
}

// containedPath enforces §6.2's containment (no .. escapes, no absolute
// paths — root registration is what retention and R3 reason about) and
// the existence rule (the file must exist unless the class is ephemeral).
//
// Both halves of the refusal are BOUNDED (#112's discipline, applied to this
// door by #155's landing): the relpath and the class come from the caller's
// argv, and a diagnostic an agent reads must not become the payload. The
// quoting stays as it was — %q where the message already quoted — so the
// shapes §6.3's examples show are unchanged.
func containedPath(art ref.Ref, root string, ephemeral int64) (string, error) {
	clean := filepath.ToSlash(filepath.Clean(art.Rel))
	if filepath.IsAbs(art.Rel) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", refuse("containment", "%q escapes the %s root; relpaths resolve inside their registered root",
			bounded(art.Rel), bounded(art.Class))
	}
	if ephemeral == 0 {
		if err := realFileUnderRoot(art, root, clean); err != nil {
			return "", err
		}
	}
	return clean, nil
}

// realFileUnderRoot demands the file exists AND truly lives under the
// registered root: the lexical check alone lets a symlink inside the
// root point anywhere (found by the S5b close review), and retention and
// R3 reason about the root.
//
// The root is joined onto the REPOSITORY ROOT — the one base R2 and R3
// already use (internal/verify/rules_fs.go). Joining it bare, as this
// function did before the amendment
// `path-roots-are-bounded-to-the-repository`, gave the column two
// resolution semantics: for an absolute root the join here reached the
// absolute location while R2/R3's join demoted it to a relative path, so
// `verify` reported as missing a root `link` had just resolved. Since the
// three writing doors refuse an out-of-bound root, only a legacy row (raw
// SQL, a loaded dump) can still hold one — and it now resolves the same
// way everywhere, which is what makes R2's out-of-bound report the single
// account of it.
func realFileUnderRoot(art ref.Ref, root, clean string) error {
	base := rootedAtRepo(root)
	full := filepath.Join(base, clean)
	if _, err := os.Stat(full); err != nil {
		// The path is composed from the dictionary root and the caller's
		// relpath, so it is bounded like every other echoed value; it keeps
		// the UNQUOTED shape §6.3's example prints, the diagnostic being the
		// reader's answer to "which base was used".
		return refuse("not-found", "file not found: %s", bounded(full))
	}
	realRoot, err := filepath.EvalSymlinks(base)
	if err != nil {
		return fmt.Errorf("resolve root: %w", err)
	}
	realFull, err := filepath.EvalSymlinks(full)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}
	rel, err := filepath.Rel(realRoot, realFull)
	if err != nil || rel == ".." || strings.HasPrefix(filepath.ToSlash(rel), "../") {
		return refuse("containment",
			"%q resolves outside the %s root (symlink escape); the real file must live under the registered root",
			bounded(art.Rel), bounded(art.Class))
	}
	return nil
}

// rootedAtRepo resolves a dictionary root against the repository root, the
// base every consumer of `path_dictionary.root` shares (§5.2, §6.2, §7 R2).
// The repository root is the tracker directory's parent, which is how
// internal/verify computes the same base; a verb runs with the repository
// root as its working directory, so the relative form is the whole
// resolution. The join is what bounds a legacy absolute root: `filepath.Join`
// cleans, so `Join(".", "/var/tmp/x")` is the repo-relative `var/tmp/x` and
// never the absolute location.
func rootedAtRepo(root string) string {
	return filepath.Join(filepath.Dir(instanceDir), root)
}

// lookupArtifactID finds an existing artifacts row by reference.
func lookupArtifactID(ctx context.Context, tx *sql.Tx, art ref.Ref) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM artifacts WHERE class = ? AND scope = ? AND relpath = ?`,
		art.Class, art.Scope, filepath.ToSlash(filepath.Clean(art.Rel))).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		// Bounded, unquoted — the shape this message already had (task #160).
		return 0, refuse("not-found", "no artifact %s", bounded(pos0(art)))
	}
	if err != nil {
		return 0, fmt.Errorf("resolve artifact: %w", err)
	}
	return id, nil
}

func unlinkArtifact(e *cli.Env, targetTok, artTok string) error {
	target, err := linkTarget(targetTok)
	if err != nil {
		return err
	}
	art, err := artifactRef(artTok)
	if err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		ctx := context.Background()
		artID, err := lookupArtifactID(ctx, tx, art)
		if err != nil {
			return nil, err
		}
		side := sideOf(target)
		res, err := tx.ExecContext(ctx, side.del, side.keyArgs(artID)...)
		if err != nil {
			return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
		}
		if n, _ := res.RowsAffected(); n == 0 {
			// Both sides bounded, both unquoted — the shape this message
			// already had (task #160). The target is echoed as the caller
			// TYPED it, not as it re-renders, which is what makes it a
			// caller-supplied value needing the bound.
			return nil, refuse("not-found", "no link between %s and %s",
				bounded(targetTok), bounded(pos0(art)))
		}
		return []Event{{Entity: canonicalEntity(target), Event: evUnlink, Detail: pos0(art)}}, nil
	})
	if err != nil {
		return err
	}
	if e.JSON {
		return printJSON(e, map[string]string{
			jsonTargetKey: targetTok, jsonArtifactKey: pos0(art), jsonActionKey: evUnlink,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "unlinked %s %s\n", targetTok, pos0(art))
	return nil
}

func archiveArtifact(e *cli.Env, artTok string, toArchived, force bool) error {
	art, err := artifactRef(artTok)
	if err != nil {
		return err
	}
	err = Write(context.Background(), func(tx *sql.Tx) ([]Event, error) {
		return setArchived(context.Background(), tx, art, toArchived, force)
	})
	if err != nil {
		return err
	}
	action := map[bool]string{true: evArchive, false: evUnarchive}[toArchived]
	if e.JSON {
		return printJSON(e, map[string]any{
			jsonArtifactKey: pos0(art), jsonActionKey: action, "archived": toArchived,
		})
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s %s\n", map[bool]string{true: "archived", false: "unarchived"}[toArchived], pos0(art))
	return nil
}

// setArchived flips one artifact's `archived` flag and returns the row the
// flip is recorded by. The entity is read back from the artifacts row
// rather than rendered from `art`: the caller's reference only has to
// RESOLVE, so `run:./out.txt` and `run:out/./x` name a row spelled neither
// way (task #106; see artifactToken).
func setArchived(ctx context.Context, tx *sql.Tx, art ref.Ref, toArchived, force bool) ([]Event, error) {
	artID, err := lookupArtifactID(ctx, tx, art)
	if err != nil {
		return nil, err
	}
	already, err := isArchived(ctx, tx, artID)
	if err != nil {
		return nil, err
	}
	if toArchived {
		if err := guardLiveHome(ctx, tx, art, artID, already, force); err != nil {
			return nil, err
		}
	}
	val := int64(0)
	event := evUnarchive
	if toArchived {
		val, event = 1, evArchive
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE artifacts SET archived = ? WHERE id = ?`, val, artID); err != nil {
		return nil, err //nolint:wrapcheck // constraint codes ride to the mapper
	}
	entity, err := artifactToken(ctx, tx, artID)
	if err != nil {
		return nil, err
	}
	return []Event{{Entity: entity, Event: event, Detail: ""}}, nil
}

// artifactToken renders the artifacts row's OWN reference — the class,
// scope and cleaned relpath the table stores — so an events entity carries
// the canonical token rather than the caller's spelling (§5.9, R8; task
// #106). `link archive`/`unarchive` accept any spelling that resolves, so
// `doc:./note.md` used to append a row R8 can never resolve, one per
// distinct dirty spelling: the events triggers are append-only and the
// creation path always cleans, so no verb could heal or remove it and
// `verify` stayed red from then on.
func artifactToken(ctx context.Context, tx *sql.Tx, artID int64) (string, error) {
	var r ref.Ref
	if err := tx.QueryRowContext(ctx,
		`SELECT class, scope, relpath FROM artifacts WHERE id = ?`, artID).
		Scan(&r.Class, &r.Scope, &r.Rel); err != nil {
		return "", fmt.Errorf("resolve artifact %d: %w", artID, err)
	}
	return pos0(r), nil
}

// guardLiveHome is §6.2's rule that archiving a live `home` hides a
// task/epic's narrative home and therefore needs `--force`. The refusal
// STANDS on an already-archived artifact — the condition is on archiving a
// live home, not on changing the flag — but it says which state it is in
// (task #98). The one message used to be given in both states, so a caller
// re-running `link archive` on a row that was already archived was told to
// "re-run with --force to archive it anyway": advice to force a flip that
// had already happened and would change nothing.
func guardLiveHome(ctx context.Context, tx *sql.Tx, art ref.Ref, artID int64, already, force bool) error {
	if force {
		return nil
	}
	live, err := liveHomeCount(ctx, tx, artID)
	if err != nil {
		return err
	}
	if live == 0 {
		return nil
	}
	if already {
		return refuse("live-home",
			"%s is ALREADY archived and is a live home for %d entities; "+
				"re-archiving would change nothing — link unarchive is the verb that moves the flag",
			pos0(art), live)
	}

	return refuse("live-home",
		"%s is a live home for %d entities; re-run with --force to archive it anyway",
		pos0(art), live)
}

// isArchived reads the flag the caller is asking to set, inside the same
// transaction that will set it: the answer only means anything where it is
// the value the UPDATE overwrites.
func isArchived(ctx context.Context, tx *sql.Tx, artID int64) (bool, error) {
	var archived int64
	if err := tx.QueryRowContext(ctx,
		`SELECT archived FROM artifacts WHERE id = ?`, artID).Scan(&archived); err != nil {
		return false, fmt.Errorf("read archived flag: %w", err)
	}

	return archived == 1, nil
}

func liveHomeCount(ctx context.Context, tx *sql.Tx, artID int64) (int64, error) {
	var n int64
	// A story's `home` counts as a task's and an epic's do (amendment
	// `a-story-link-is-read-where-its-siblings-are`).
	err := tx.QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM task_artifacts WHERE artifact = ?1 AND role = ?2)
		     + (SELECT COUNT(*) FROM epic_artifacts WHERE artifact = ?1 AND role = ?2)
		     + (SELECT COUNT(*) FROM story_artifacts WHERE artifact = ?1 AND role = ?2)`,
		artID, roleHome).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("live-home count: %w", err)
	}
	return n, nil
}
