// Package scaffold implements `init` (§9): the one command that turns an
// empty repo into a tracker. It creates the database (seeding meta and the
// default path dictionary), writes the deterministic dump and STATE.md, and
// generates every documentation artifact §9/§11 mandate — READMEs, the ADR
// template, PROMPT.md, AGENTS.md, the `.claude/` rule and skill, and the
// .gitignore entries. Hooks are S8b's; the SessionStart settings file ships
// here as static text (it names verbs, not code).
package scaffold

import (
	"bytes"
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Spoloborota/selftracked/internal/derived"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

//go:embed templates
var templates embed.FS

const (
	instanceDir = instance.DirName
	dbFile      = "db.sqlite"
	dumpFile    = "dump.sql"
	stateFile   = "STATE.md"
	hooksDir    = instanceDir + "/hooks"
	dirMode     = 0o750
	fileMode    = 0o644
	execMode    = 0o755
	// dbMode is owner-only: the tracker database, matching the rebuild's
	// temp-file mode.
	dbMode = 0o600

	// Target paths referenced in more than one place.
	promptTarget   = "PROMPT.md"
	agentsTarget   = "AGENTS.md"
	workReadme     = "work/README.md"
	settingsTarget = ".claude/settings.json"

	// settingsTemplate is the embedded source both the staticFiles row and
	// settingsRecipe render, so the printed recipe cannot drift from the
	// installed file by way of two literals kept in step by hand.
	settingsTemplate = "templates/claude_settings.json"
)

// defaultRoots is the seeded path dictionary (§5.2, D14 minimal seed): the
// five classes every tracker starts with, each with its conventional root.
// init CREATES every root so a fresh `verify` is green (INV-064).
var defaultRoots = []struct {
	class, root string
	ephemeral   int
}{
	{"research", "docs/research", 0},
	{"adr", "docs/decisions", 0},
	{"workdir", "work", 1},
	{"run", "work/runs", 1},
	{"report", "work/reports", 0},
}

// staticFiles maps an embedded template to its path under the repo root.
// These are written on a fresh init; on adoption (see writeStatic) a few
// are protected from clobbering a host project's own files.
var staticFiles = []struct{ tmpl, target string }{
	{"templates/PROMPT.md", promptTarget},
	{"templates/AGENTS.md", agentsTarget},
	{"templates/adr_template.md", "docs/decisions/_template.md"},
	{"templates/readme_research.md", "docs/research/README.md"},
	{"templates/readme_decisions.md", "docs/decisions/README.md"},
	{"templates/readme_work.md", workReadme},
	{"templates/readme_runs.md", "work/runs/README.md"},
	{"templates/readme_reports.md", "work/reports/README.md"},
	{"templates/claude_rule.md", ".claude/rules/selftracked.md"},
	{"templates/claude_skill.md", ".claude/skills/selftracked/SKILL.md"},
	{settingsTemplate, settingsTarget},
}

// writeScaffold sets up (or refreshes) a tracker under root. It is
// deliberately non-destructive:
//
//   - A clone — a tracked dump.sql present with no local db.sqlite (the DB
//     is gitignored) — is NEVER re-initialised: init would overwrite the
//     tracked state with an empty one. It refuses and points at `load`,
//     even with --force, because a clone's truth is its dump.
//   - An existing tracker (db.sqlite present) refuses without --force. With
//     --force it is REFRESHED, not rebuilt: the derived files (dump, STATE)
//     are regenerated from the existing database and the generated docs are
//     refreshed — no row is dropped, the DB is opened read-only.
//   - A fresh repo gets the full build.
//
// Generated documents are never overwritten if they already exist
// (writeStatic), so an adopted repo's own PROMPT.md/README/ADR files
// survive; only files init itself owns exclusively (the dump, STATE.md, the
// database) are rewritten. The relative paths writeStatic preserved travel
// back to the caller so the verb can name them (amendment
// `init-names-what-it-preserved`).
func writeScaffold(ctx context.Context, root string, force bool) ([]string, error) {
	hasDB, err := guardExisting(filepath.Join(root, instanceDir), force)
	if err != nil {
		return nil, err
	}
	if err := makeDirs(root); err != nil {
		return nil, err
	}
	if err := buildOrRefresh(ctx, root, hasDB); err != nil {
		return nil, err
	}
	preserved, err := writeStatic(root)
	if err != nil {
		return nil, err
	}
	if err := writeHooks(root); err != nil {
		return nil, err
	}
	if err := mergeGitignore(root); err != nil {
		return nil, err
	}
	return preserved, nil
}

// guardExisting enforces the non-destructive contract and reports whether a
// local database is present. A clone (tracked dump, no DB) is never
// re-initialised; an existing tracker refuses without --force.
func guardExisting(instance string, force bool) (bool, error) {
	hasDB := exists(filepath.Join(instance, dbFile))
	hasDump := exists(filepath.Join(instance, dumpFile))
	if hasDump && !hasDB {
		return false, &cloneError{path: filepath.Join(instance, dumpFile)}
	}
	if hasDB && !force {
		return false, &existsError{path: filepath.Join(instance, dbFile)}
	}
	return hasDB, nil
}

// buildOrRefresh builds a fresh database or, when one already exists (the
// --force path), refreshes the derived files from it without dropping a row.
func buildOrRefresh(ctx context.Context, root string, hasDB bool) error {
	if hasDB {
		return refreshDatabase(ctx, root) // --force: keep the data
	}
	return buildDatabase(ctx, root) // fresh
}

// hookFiles are the generated git hooks (§9). They are TRACKED (not
// gitignored, INV-401): the tracked surface a clone inherits so
// `core.hooksPath .selftracked/hooks` activates the same gate everywhere.
var hookFiles = []struct{ tmpl, name string }{
	{"templates/hooks/pre-commit", "pre-commit"},
	{"templates/hooks/post-commit", "post-commit"},
}

// writeHooks writes the pre-commit and post-commit scripts executable,
// under the selftracked-owned .selftracked/hooks/. Unlike the generated
// docs (writeStatic), these are always rewritten: they live in
// selftracked's own namespace, never an adopter's, so a refresh keeps them
// current rather than preserving a stale copy.
func writeHooks(root string) error {
	for _, h := range hookFiles {
		content, err := templates.ReadFile(h.tmpl)
		if err != nil {
			return fmt.Errorf("init: read hook %s: %w", h.tmpl, err)
		}
		target := filepath.Join(root, hooksDir, h.name)
		if err := os.WriteFile(target, content, execMode); err != nil {
			return fmt.Errorf("init: write hook %s: %w", h.name, err)
		}
		// os.WriteFile only applies the mode when creating the file; a
		// --force refresh over an existing hook that lost its +x (a prior
		// checkout, an umask, core.fileMode=false) would otherwise stay
		// non-executable and git would silently skip it. Chmod unconditionally.
		if err := os.Chmod(target, execMode); err != nil {
			return fmt.Errorf("init: chmod hook %s: %w", h.name, err)
		}
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// makeDirs creates the instance dir, every seeded root, and the .claude
// subdirectories.
func makeDirs(root string) error {
	fixed := []string{instanceDir, hooksDir, ".claude/rules", ".claude/skills/selftracked"}
	dirs := make([]string, 0, len(fixed)+len(defaultRoots))
	dirs = append(dirs, fixed...)
	for _, r := range defaultRoots {
		dirs = append(dirs, r.root)
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), dirMode); err != nil {
			return fmt.Errorf("init: mkdir %s: %w", d, err)
		}
	}
	return nil
}

// buildDatabase creates a fresh DB (schema.Create seeds meta), seeds the
// default path dictionary, and writes the derived files.
func buildDatabase(ctx context.Context, root string) error {
	dbPath := filepath.Join(root, instanceDir, dbFile)
	// Pre-create the file at 0600 before SQLite opens it: opening an
	// existing empty file reuses that file (and its mode) instead of
	// creating a fresh one at the OS default under the process umask
	// (task #329). O_EXCL is safe here: guardExisting refuses, and
	// buildOrRefresh routes to refreshDatabase, whenever dbPath already
	// exists, so this call never finds a leftover.
	// init creates the target repository's own database by design.
	f, err := os.OpenFile(dbPath, os.O_CREATE|os.O_EXCL, dbMode) //nolint:gosec // by design
	if err != nil {
		return fmt.Errorf("init: create db file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("init: create db file: %w", err)
	}
	db, err := schema.Open(dbPath)
	if err != nil {
		return fmt.Errorf("init: open db: %w", err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(ctx, db); err != nil {
		return fmt.Errorf("init: create schema: %w", err)
	}
	// schema.Create has committed the seeded meta rows: §6.1's `wrote_row`
	// is "the invocation committed a tracker row", and `init` does. Only the
	// rows a pure rebuild lands (`load`) are exempt by the spec's own words.
	telemetry.PublishWroteRow()
	if err := seedPathDictionary(ctx, db); err != nil {
		return err
	}
	return writeDerived(ctx, root, db)
}

// refreshDatabase regenerates the derived files from an EXISTING database
// (the --force path). The DB is opened read-only: --force refreshes the
// tracker's generated surfaces, it does not touch a single tracked row.
func refreshDatabase(ctx context.Context, root string) error {
	dbPath := filepath.Join(root, instanceDir, dbFile)
	db, err := schema.OpenRead(dbPath)
	if err != nil {
		return fmt.Errorf("init: open db: %w", err)
	}
	defer func() { _ = db.Close() }()
	return writeDerived(ctx, root, db)
}

// writeDerived serializes the dump and renders STATE.md in the §6.1/§8.3
// order — dump file, THEN STATE.md, THEN the sidecar — so a crash between
// steps leaves derived files stale, never a sidecar that certifies a dump
// paired with the wrong STATE.md. That order is no longer init's own: it
// is the shared derived writer's, which is why init cannot use the
// composite dump.WriteFiles (it writes the sidecar immediately after the
// dump; the S5a close review split those functions for exactly this
// reason).
func writeDerived(ctx context.Context, root string, db *sql.DB) error {
	writer := derived.NewAtRoot(root, derived.Options{
		Wrap: func(stage derived.Stage, err error) error { return wrapDerived(root, stage, err) },
		// init writes STATE.md with writeAt's plain os.WriteFile, the way it
		// always has: it is building the repository, so there is no reader to
		// tear a write for, and its refusal names the file.
		PlainStateWrite: true,
	})
	//nolint:wrapcheck // wrapDerived applied init's own prose to every stage
	return writer.All(ctx, db)
}

// wrapDerived keeps init's per-stage refusal prose, unchanged by the move
// of the writes themselves into the shared derived writer.
func wrapDerived(root string, stage derived.Stage, err error) error {
	switch stage {
	case derived.StageSerialize:
		return fmt.Errorf("init: serialize: %w", err)
	case derived.StageDump:
		return fmt.Errorf("init: write dump: %w", err)
	case derived.StageRender:
		return fmt.Errorf("init: render STATE.md: %w", err)
	case derived.StageState:
		return fmt.Errorf("init: write %s: %w", filepath.Join(root, stateFile), err)
	case derived.StageSidecar:
		return fmt.Errorf("init: write sidecar: %w", err)
	}
	return err
}

func seedPathDictionary(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("init: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, r := range defaultRoots {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES (?, '', ?, ?)`,
			r.class, r.root, r.ephemeral); err != nil {
			return fmt.Errorf("init: seed path %s: %w", r.class, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("init: commit seed: %w", err)
	}
	return nil
}

// writeStatic writes every generated document, skipping any target that
// already exists. init cannot tell an adopter's own PROMPT.md / README /
// ADR template from a stale selftracked copy, so it never overwrites one —
// a generated doc is authored once, and refreshing it is a delete-and-init
// the owner performs deliberately. Only the files init owns exclusively
// (the dump, STATE.md, the DB) are rewritten on --force. It returns the
// relative paths it preserved, in staticFiles order, so the verb can name
// them (amendment `init-names-what-it-preserved`).
func writeStatic(root string) ([]string, error) {
	var preserved []string
	for _, f := range staticFiles {
		target := filepath.Join(root, f.target)
		if exists(target) {
			preserved = append(preserved, f.target)
			continue // never clobber an existing file
		}
		content, err := templates.ReadFile(f.tmpl)
		if err != nil {
			return nil, fmt.Errorf("init: read template %s: %w", f.tmpl, err)
		}
		if err := writeAt(target, content); err != nil {
			return nil, err
		}
	}
	return preserved, nil
}

// preservedNotice is the one line init adds when the never-overwrite rule
// fired: it names every relative path the run left alone, on `paths set`'s
// warn contract — same stream, exit 0, the run still succeeded. When
// .claude/settings.json is among them the notice carries the settings
// recipe too, because that skip is the one with a silent consequence.
func preservedNotice(preserved []string) string {
	notice := "preserved existing files (never overwritten): " + strings.Join(preserved, ", ")
	if slices.Contains(preserved, settingsTarget) {
		notice += "\n" + settingsRecipe()
	}
	return notice
}

// settingsRecipe is the detect-and-advise text for an incumbent
// .claude/settings.json — chainingRecipe's posture applied to the one
// integration surface init used to skip silently. It states the
// consequence (no SessionStart hook, so `prime` never reaches the agent's
// context) and prints the SessionStart entry to add to the incumbent file's
// `hooks` object, rendered from the SAME embedded template a clean init
// installs: the printed recipe is derived from those bytes, so it cannot
// drift from what the installation would have written.
func settingsRecipe() string {
	consequence := settingsTarget + " existed and was preserved: the SessionStart hook was NOT installed,\n" +
		"so strk prime will not reach the agent's context at session start."
	// Every early return below is the degrade path — unreachable for a
	// well-formed build, since the template is embedded and
	// TestPreservedNoticeCarriesTheSettingsRecipe pins its shape. If it
	// ever fails to parse, the consequence is still the load-bearing half
	// of the notice: the adopter learns the hook is missing and can copy
	// the entry out of the template itself, so degrading to those two
	// lines loses advice, never the warning.
	raw, err := templates.ReadFile(settingsTemplate)
	if err != nil {
		return consequence
	}
	var doc struct {
		Hooks map[string]json.RawMessage `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return consequence
	}
	// The SessionStart MEMBER is printed, never the enclosing "hooks"
	// object: a literal paste of a second top-level "hooks" key is
	// resolved by most JSON tooling in favour of the last occurrence,
	// silently discarding the hooks the adopter already had.
	member, ok := doc.Hooks["SessionStart"]
	if !ok {
		return consequence
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, member, "    ", "  "); err != nil {
		return consequence
	}
	return consequence + "\n" +
		`Add this entry to the "hooks" object of ` + settingsTarget + ` (create "hooks" if it is absent):` + "\n" +
		`    "SessionStart": ` + indented.String()
}

// mergeGitignore appends the selftracked entries to any existing
// .gitignore (or creates it), never duplicating a line already present.
func mergeGitignore(root string) error {
	want, err := templates.ReadFile("templates/gitignore")
	if err != nil {
		return fmt.Errorf("init: read gitignore template: %w", err)
	}
	target := filepath.Join(root, ".gitignore")
	//nolint:gosec // init reads/writes the target repo's own .gitignore by design
	existing, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("init: read .gitignore: %w", err)
	}
	if len(existing) == 0 {
		if err := writeAt(target, want); err != nil {
			return fmt.Errorf("init: write .gitignore: %w", err)
		}
		return nil
	}
	add := gitignoreAdditions(existing, want)
	if add == "" {
		return nil
	}
	merged := string(existing)
	if !strings.HasSuffix(merged, "\n") {
		merged += "\n"
	}
	merged += "\n# selftracked\n" + add
	if err := writeAt(target, []byte(merged)); err != nil {
		return fmt.Errorf("init: merge .gitignore: %w", err)
	}
	return nil
}

// GitignoreEntries returns the template's anchored entries — exactly the
// non-comment lines mergeGitignore adds, in template order. §7's R18 reads
// the set from here rather than restating it, so the installer and the rule
// that judges `adopt.gitignore = merged` can never describe two different
// sets: a line added to the template is a line R18 starts requiring, with no
// second edit anywhere.
func GitignoreEntries() []string {
	want, err := templates.ReadFile("templates/gitignore")
	if err != nil {
		// Unreachable: the file is embedded at build time.
		return nil
	}
	var out []string
	for line := range strings.SplitSeq(string(want), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		out = append(out, t)
	}
	return out
}

// gitignoreAdditions returns the non-comment lines of want not already
// present in existing, each newline-terminated (empty if nothing to add).
func gitignoreAdditions(existing, want []byte) string {
	present := map[string]bool{}
	for line := range strings.SplitSeq(string(existing), "\n") {
		present[strings.TrimSpace(line)] = true
	}
	var add strings.Builder
	for line := range strings.SplitSeq(string(want), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") || present[t] {
			continue
		}
		add.WriteString(line + "\n")
	}
	return add.String()
}

// writeAt writes b to path with the standard file mode.
func writeAt(path string, b []byte) error {
	//nolint:gosec // init writes files at the target repo root by design
	if err := os.WriteFile(path, b, fileMode); err != nil {
		return fmt.Errorf("init: write %s: %w", path, err)
	}
	return nil
}

// existsError is init's refusal when a tracker already exists and --force
// was not given.
type existsError struct{ path string }

func (e *existsError) Error() string {
	return e.path + " already exists; pass --force to refresh the generated files (the database is preserved)"
}

// cloneError is init's refusal on a clone: a tracked dump with no local DB.
// Re-initialising would discard the tracked state, so init points at load.
type cloneError struct{ path string }

func (e *cloneError) Error() string {
	return "a tracked " + e.path + " is present but there is no local database; " +
		"run strk load to rebuild it — init would discard the tracked state"
}
