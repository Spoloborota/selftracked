// Package scaffold implements `init` (§9): the one command that turns an
// empty repo into a tracker. It writes inside `.selftracked/` and nothing
// else (amendment `the-tracker-arrives-as-a-plugin`): the database (seeding
// meta and the default path dictionary), the deterministic dump, the
// generated git hooks, the instance's ignore file and the seeded class
// roots. The agent contract, the skill, the rule and the settings fragment
// ship in the plugin; the class READMEs and the ADR template are offered by
// the adoption skill's layout stage. STATE.md is written inside the instance
// by default; the layout stage may move it to the repository root (§9).
package scaffold

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Spoloborota/selftracked/internal/derived"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/statepath"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

//go:embed templates
var templates embed.FS

const (
	instanceDir = instance.DirName
	dbFile      = "db.sqlite"
	dumpFile    = "dump.sql"
	hooksDir    = instanceDir + "/hooks"
	dirMode     = 0o750
	fileMode    = 0o644
	execMode    = 0o755
	// dbMode is owner-only: the tracker database, matching the rebuild's
	// temp-file mode.
	dbMode = 0o600
)

// defaultRoots is the seeded path dictionary (§5.2, D14 minimal seed): the
// five classes every tracker starts with, each at its conventional root
// under the instance directory — init's own namespace, so a fresh init
// lands nothing in the adopter's tree (§9 stage 4; the layout stage moves
// a root into the repository with `paths set`). init CREATES every root so
// a fresh `verify` is green (INV-064: R2 wants every dictionary root to
// exist) and leaves an empty tracked keeper in each, so a clone is too.
var defaultRoots = []struct {
	class, root string
	ephemeral   int
}{
	{"research", instanceDir + "/docs/research", 0},
	{"adr", instanceDir + "/docs/decisions", 0},
	{"workdir", instanceDir + "/work", 1},
	{"run", instanceDir + "/work/runs", 1},
	{"report", instanceDir + "/work/reports", 0},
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
// Every file init writes is its own (the dump, STATE.md, the database, the
// hooks, the ignore file), so each is rewritten on --force and nothing of
// an adopter's is read or preserved: the never-overwrite rule of amendment
// `init-names-what-it-preserved` now governs the adoption stages that write
// into adopter-owned files (§9), and init's `preserved` list is empty by
// construction.
func writeScaffold(ctx context.Context, root string, force bool) error {
	hasDB, err := guardExisting(filepath.Join(root, instanceDir), force)
	if err != nil {
		return err
	}
	if err := makeDirs(root, !hasDB); err != nil {
		return err
	}
	// The ignore file is written before the database it protects is
	// created: it is the database's only protection from a blanket `git
	// add`, so a failure later in this run never leaves db.sqlite unignored.
	if err := writeIgnoreFile(root); err != nil {
		return err
	}
	if err := buildOrRefresh(ctx, root, hasDB); err != nil {
		return err
	}
	return writeHooks(root)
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
// under the selftracked-owned .selftracked/hooks/. They are always
// rewritten: they live in selftracked's own namespace, never an adopter's,
// so a refresh keeps them current rather than preserving a stale copy.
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

// makeDirs creates the instance dir and the hooks dir and, on a fresh init
// only (seedRoots), every seeded root — all of them under the instance. On
// an existing tracker the dictionary, not the seed, says where the roots
// are: a root the layout stage moved with `paths set` must not reappear at
// its seeded place on --force, so the refresh creates no root at all.
//
// The directories are made by a plain MkdirAll, which follows a symbolic
// link on the way: ADR 0001 leaves the layout of a repository undefended
// against the repository itself, and an instance linked into shared or
// synced storage is a layout it keeps working. The keeper files below are
// written the same way.
func makeDirs(root string, seedRoots bool) error {
	fixed := []string{instanceDir, hooksDir}
	dirs := make([]string, 0, len(fixed)+len(defaultRoots))
	dirs = append(dirs, fixed...)
	if seedRoots {
		for _, r := range defaultRoots {
			dirs = append(dirs, r.root)
		}
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), dirMode); err != nil {
			return fmt.Errorf("init: mkdir %s: %w", d, err)
		}
	}
	if seedRoots {
		return keepSeededRoots(root)
	}
	return nil
}

// RootKeeper is the empty file init leaves in every seeded root (§5.2, §9;
// amendment `seeded-roots-survive-a-clone`). git tracks no directory, so a
// seeded root holding nothing would be absent from every clone and red on
// R2 there; the keeper is what carries it across.
const RootKeeper = ".gitkeep"

// keepSeededRoots writes the keeper into each seeded root, leaving one that
// is already there untouched (O_EXCL: a link at the keeper's own name is
// left as it is too). Like every other write of init the path is opened
// as given, following a link on the way to the root (ADR 0001): an
// instance linked into shared storage is initialised where the link points.
func keepSeededRoots(root string) error {
	for _, r := range defaultRoots {
		// init writes into the target repository's own instance by design.
		keeper := filepath.Join(root, r.root, RootKeeper)
		f, err := os.OpenFile(keeper, os.O_CREATE|os.O_EXCL|os.O_WRONLY, fileMode) //nolint:gosec // by design
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("init: keep %s: %w", r.root, err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("init: keep %s: %w", r.root, err)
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
		return fmt.Errorf("init: write %s: %w", statepath.Resolve(filepath.Join(root, instanceDir)), err)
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

// IgnoreFile is the instance's ignore file, relative to the repository
// root (§9, amendment `the-ignore-file-lives-in-the-instance`). §7's R18
// reads the path from here, so the installer and the rule name one file.
const IgnoreFile = instanceDir + "/.gitignore"

// writeIgnoreFile writes the instance's ignore file whole, on every init
// that proceeds, as the hooks are written: the file is the tool's own, so
// there is nothing of an adopter's to merge into. The repository-root
// .gitignore is the adopter's file and is neither read nor written.
//
// The path is checked with os.Lstat first, so a symbolic link there is never
// followed: when anything other than a regular file sits there, init refuses
// with the path rather than write through it.
func writeIgnoreFile(root string) error {
	want, err := templates.ReadFile("templates/gitignore")
	if err != nil {
		return fmt.Errorf("init: read gitignore template: %w", err)
	}
	path := filepath.Join(root, filepath.FromSlash(IgnoreFile))
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return &notRegularError{path: path}
	}
	return writeAt(path, want)
}

// GitignoreEntries returns the template's anchored entries — exactly the
// non-comment lines of the file writeIgnoreFile writes, in template order.
// §7's R18 reads the set from here rather than restating it, so the
// installer and the rule that judges `adopt.gitignore = merged` can never
// describe two different sets: a line added to the template is a line R18
// starts requiring, with no second edit anywhere.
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

// writeAt writes b to path with the standard file mode.
func writeAt(path string, b []byte) error {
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
// Re-initialising would discard the state the dump holds, so init points at
// load. When the dump itself is damaged load refuses it too, and no verb
// repairs a tracked file: the message names the git command that restores
// it, and what that command discards, so the refusal is not a dead end. The
// command names HEAD, so it takes the committed version both when a damaged
// copy is staged and when the path is unmerged after a conflicted merge;
// without HEAD git takes the staged copy and refuses an unmerged path. init
// does not ask git whether the file is tracked, so the message does not
// call it tracked; where HEAD holds no copy of it, the command fails and
// changes nothing.
type cloneError struct{ path string }

func (e *cloneError) Error() string {
	return e.path + " is present but there is no local database; " +
		"run strk load to rebuild it — init would discard the state the dump holds; " +
		"if load refuses the dump, git checkout HEAD -- " + e.path +
		" restores its committed version (uncommitted edits to it are lost)" +
		"; if the committed version is refused too, the commit that brought it has to be corrected where it was made"
}

// notRegularError is init's refusal to write the instance's ignore file
// through anything that is not a regular file. A symbolic link there — a
// tracked one arrives with every clone — would have init overwrite whatever
// the link points at, outside the instance; a special file would take the
// template's bytes and protect nothing. The repair is named with --force:
// on an existing tracker plain init refuses `exists` before it reaches the
// file, and on a fresh directory the flag changes nothing.
type notRegularError struct{ path string }

func (e *notRegularError) Error() string {
	return "init: " + e.path + " is not a regular file (a symbolic link or a special file); " +
		"init does not write through it — remove it and run strk init --force"
}
