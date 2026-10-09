package scaffold

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/statepath"
)

var updateGolden = flag.Bool("update-golden", false, "regenerate the init golden files")

const goldenDir = "testdata/golden"

// stateFile is the projection's name; the scaffold writes it inside the instance.
const stateFile = statepath.File

// dbFileRel is the one generated file excluded from golden comparison:
// db.sqlite's bytes are not deterministic across runs.
const dbFileRel = ".selftracked/db.sqlite"

// TestInitGolden regenerates every deterministic artifact `init` writes and
// compares it byte-for-byte to a tracked golden copy. The golden files ARE
// the review surface for what a fresh tracker ships; -update-golden
// regenerates them FROM the code (never hand-edit them to match).
func TestInitGolden(t *testing.T) {
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	got := walkFiles(t, root)

	if *updateGolden {
		regenGolden(t, root, got)
		return
	}
	// Every generated file (bar the binary DB) must match its golden.
	for _, rel := range got {
		if rel == dbFileRel {
			continue
		}
		gp := filepath.Join(goldenDir, rel)
		want, err := os.ReadFile(gp)
		if err != nil {
			t.Fatalf("no golden for %s (run: go test ./internal/scaffold -update-golden): %v", rel, err)
		}
		have, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		if string(have) != string(want) {
			t.Errorf("%s differs from its golden; regenerate with -update-golden if intended", rel)
		}
	}
	// No orphan goldens: a golden with no matching generated file means init
	// stopped writing something.
	assertNoOrphanGoldens(t, got)
}

func walkFiles(t *testing.T, root string) []string {
	t.Helper()
	var rels []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rels = append(rels, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rels)
	return rels
}

func regenGolden(t *testing.T, root string, rels []string) {
	t.Helper()
	if err := os.RemoveAll(goldenDir); err != nil {
		t.Fatal(err)
	}
	for _, rel := range rels {
		if rel == dbFileRel {
			continue
		}
		src := filepath.Join(root, rel)
		dst := filepath.Join(goldenDir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("regenerated %d golden files under %s", len(rels)-1, goldenDir)
}

func assertNoOrphanGoldens(t *testing.T, got []string) {
	t.Helper()
	present := map[string]bool{}
	for _, r := range got {
		present[r] = true
	}
	err := filepath.WalkDir(goldenDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(goldenDir, p)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); !present[rel] {
			t.Errorf("orphan golden %s: init no longer writes it", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestInitSeedsMetaAndPaths covers INV-418 (meta system rows) and INV-064
// (the default path dictionary), read from the DB init built.
func TestInitSeedsMetaAndPaths(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	db, err := schema.Open(filepath.Join(root, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	var version, boundary string
	if err := db.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT value FROM meta WHERE key='events_archived_through'`).Scan(&boundary); err != nil {
		t.Fatal(err)
	}
	if version == "" || boundary != "0" {
		t.Fatalf("meta seed wrong: schema_version=%q events_archived_through=%q", version, boundary)
	}
	// Assert the SPECIFIC seeded classes, not just a count against the same
	// slice that produced them — and that none of the opt-in classes
	// (INV-404: documented, never pre-registered) leaked into the seed.
	seeded := map[string]int{}
	rows, err := db.Query(`SELECT class, ephemeral FROM path_dictionary`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var class string
		var ephemeral int
		if err := rows.Scan(&class, &ephemeral); err != nil {
			t.Fatal(err)
		}
		seeded[class] = ephemeral
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"research": 0, "adr": 0, "workdir": 1, "run": 1, "report": 0}
	if len(seeded) != len(want) {
		t.Fatalf("seeded classes = %v, want %v", seeded, want)
	}
	for class, eph := range want {
		if got, ok := seeded[class]; !ok || got != eph {
			t.Errorf("class %s: seeded=%v (present=%v), want ephemeral=%d", class, got, ok, eph)
		}
	}
	// Every seeded root lies under the instance (§9 stage 4, amendment
	// `the-tracker-arrives-as-a-plugin`: init writes inside .selftracked/
	// and nothing else) and exists on disk, so a fresh verify is green on
	// R2 without a directory in the adopter's tree.
	roots, err := db.Query(`SELECT class, root FROM path_dictionary`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = roots.Close() }()
	for roots.Next() {
		var class, dir string
		if err := roots.Scan(&class, &dir); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(dir, instanceDir+"/") {
			t.Errorf("class %s: root %q lies outside %s/", class, dir, instanceDir)
		}
		if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir))); err != nil || !fi.IsDir() {
			t.Errorf("class %s: root %q was not created (%v)", class, dir, err)
		}
	}
	if err := roots.Err(); err != nil {
		t.Fatal(err)
	}
	for _, optIn := range []string{"runbook", "guide", "rfc", "src", "external"} {
		if _, present := seeded[optIn]; present {
			t.Errorf("opt-in class %q must NOT be pre-registered (INV-404)", optIn)
		}
	}
}

// TestInitForcePreservesData covers INV-188's --force: a second init
// refuses without it, and --force REFRESHES rather than rebuilds — a task
// recorded before the re-init must survive (the close review's data-loss
// finding: --force must not silently destroy a populated tracker).
func TestInitForcePreservesData(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	ctx := context.Background()
	if err := writeScaffold(ctx, root, false); err != nil {
		t.Fatal(err)
	}
	execOn(t, root, `INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('keep me','OPEN','d','d')`)

	var ee *existsError
	if err := writeScaffold(ctx, root, false); !errors.As(err, &ee) {
		t.Fatalf("second init without --force must refuse with existsError, got %v", err)
	}
	assertRefusal(t, ee, "exists")
	if err := writeScaffold(ctx, root, true); err != nil {
		t.Fatalf("second init with --force must succeed, got %v", err)
	}
	if n := countTasks(t, root, "keep me"); n != 1 {
		t.Fatalf("--force destroyed tracked data: 'keep me' task count = %d, want 1", n)
	}
}

// TestInitRefusesOnClone covers the CRITICAL guard: a clone has the tracked
// dump.sql but no (gitignored) db.sqlite; init must refuse and point at
// load rather than overwrite the tracked state — even with --force.
func TestInitRefusesOnClone(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, instanceDir), 0o750); err != nil {
		t.Fatal(err)
	}
	const tracked = "-- tracked dump, do not clobber\n"
	writeFile(t, root, filepath.Join(instanceDir, dumpFile), tracked)

	var ce *cloneError
	if err := writeScaffold(context.Background(), root, false); !errors.As(err, &ce) {
		t.Fatalf("init on a clone must refuse with cloneError, got %v", err)
	}
	assertRefusal(t, ce, "clone")
	// The refusal points at load, and at git for a dump load refuses too,
	// naming the committed version and what the command discards.
	for _, want := range []string{
		"run strk load to rebuild it",
		"git checkout HEAD -- " + ce.path,
		"(uncommitted edits to it are lost)",
	} {
		if !strings.Contains(ce.Error(), want) {
			t.Errorf("the clone refusal must say %q; got %q", want, ce.Error())
		}
	}
	if err := writeScaffold(context.Background(), root, true); !errors.As(err, &ce) {
		t.Fatalf("--force must NOT override the clone guard, got %v", err)
	}
	if got := readFile(t, root, filepath.Join(instanceDir, dumpFile)); got != tracked {
		t.Fatalf("init clobbered a clone's tracked dump: %q", got)
	}
}

func execOn(t *testing.T, root, query string, args ...any) {
	t.Helper()
	db, err := schema.Open(filepath.Join(root, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func countTasks(t *testing.T, root, title string) int {
	t.Helper()
	db, err := schema.Open(filepath.Join(root, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM tasks WHERE title = ?`, title).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestInitDoesNotClobberAdopterFiles covers the adoption posture: init
// writes inside .selftracked/ and nothing else (§9, amendment
// `the-tracker-arrives-as-a-plugin`), so an adopter's AGENTS.md, Claude
// settings and root .gitignore survive untouched, and the documents the
// pre-plugin scaffold used to write never appear.
func TestInitDoesNotClobberAdopterFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "MY OWN AGENTS FILE\n")
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".claude/settings.json", "{\"mine\":true}\n")
	writeFile(t, root, ".gitignore", "node_modules/\n")
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, "AGENTS.md"); got != "MY OWN AGENTS FILE\n" {
		t.Fatalf("init clobbered the adopter's AGENTS.md: %q", got)
	}
	if got := readFile(t, root, ".claude/settings.json"); got != "{\"mine\":true}\n" {
		t.Fatalf("init clobbered the adopter's .claude/settings.json: %q", got)
	}
	// The repository-root .gitignore is the adopter's file: init neither
	// reads nor writes it (§9, amendment
	// `the-ignore-file-lives-in-the-instance`). The safety lines live in the
	// instance's own ignore file, written whole from the template.
	const adopterIgnore = "node_modules/\n"
	if got := readFile(t, root, ".gitignore"); got != adopterIgnore {
		t.Fatalf("init touched the adopter's root .gitignore: %q", got)
	}
	tmpl, err := templates.ReadFile("templates/gitignore")
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, IgnoreFile); got != string(tmpl) {
		t.Fatalf("%s is not the template, byte for byte:\n%q", IgnoreFile, got)
	}
	// The pre-plugin scaffold's documents are not written: the contract,
	// the skill, the rule and the settings ship in the plugin, the class
	// READMEs and the ADR template are offered by the layout stage.
	for _, rel := range []string{
		"PROMPT.md", ".claude/rules/selftracked.md", ".claude/skills/selftracked/SKILL.md",
		"docs", "work",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Errorf("init wrote %s outside the instance (stat err = %v)", rel, err)
		}
	}
	// The instance's file is the tool's own, as the hooks are: a forced
	// init writes it whole again, so a hand edit does not survive, and the
	// root file stays untouched on that path too.
	writeFile(t, root, IgnoreFile, "hand edit\n")
	if err := writeScaffold(context.Background(), root, true); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, IgnoreFile); got != string(tmpl) {
		t.Fatalf("forced re-init did not rewrite %s whole: %q", IgnoreFile, got)
	}
	if got := readFile(t, root, ".gitignore"); got != adopterIgnore {
		t.Fatalf("forced re-init touched the adopter's root .gitignore: %q", got)
	}
}

// TestInitWritesNoRootIgnoreFile: in a repository that has no .gitignore,
// init creates none — nothing it must hide lies outside the instance.
func TestInitWritesNoRootIgnoreFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("init created a root .gitignore (stat err = %v)", err)
	}
}

// TestInitForceCreatesNoSeededRoot: --force on an existing tracker
// regenerates the derived pair, the sidecar, the hooks and the ignore file
// (§9) and creates no root directory — the dictionary, not the seed, says
// where the roots are, and a root the layout stage moved away must not
// reappear at its seeded place. A fresh init still creates every seeded
// root (TestInitSeedsMetaAndPaths).
func TestInitForceCreatesNoSeededRoot(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	ctx := context.Background()
	if err := writeScaffold(ctx, root, false); err != nil {
		t.Fatal(err)
	}
	seeded := filepath.Join(root, instanceDir, "docs", "research")
	if err := os.RemoveAll(seeded); err != nil {
		t.Fatal(err)
	}
	if err := writeScaffold(ctx, root, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(seeded); !os.IsNotExist(err) {
		t.Fatalf("init --force recreated the seeded root %s (stat err = %v)", seeded, err)
	}
	// Nor does it put back a keeper the adopter removed from a root that
	// is still there.
	keeper := filepath.Join(root, instanceDir, "docs", "decisions", RootKeeper)
	if err := os.Remove(keeper); err != nil {
		t.Fatal(err)
	}
	if err := writeScaffold(ctx, root, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(keeper); !os.IsNotExist(err) {
		t.Fatalf("init --force recreated %s (stat err = %v)", keeper, err)
	}
}

// TestInitKeepsEverySeededRootAcrossAClone: git tracks files, never
// directories, so a seeded root holding nothing would be missing from every
// clone and red on R2 there. A fresh init leaves an empty keeper in each;
// what a clone receives is modelled by copying the files alone into a new
// tree, where every seeded root must exist again.
func TestInitKeepsEverySeededRootAcrossAClone(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	for _, r := range defaultRoots {
		info, err := os.Lstat(filepath.Join(root, r.root, RootKeeper))
		if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
			t.Fatalf("the seeded root %s must hold an empty regular %s (info %v, err %v)", r.root, RootKeeper, info, err)
		}
	}
	clone := t.TempDir()
	for _, rel := range walkFiles(t, root) {
		dst := filepath.Join(clone, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range defaultRoots {
		if info, err := os.Stat(filepath.Join(clone, r.root)); err != nil || !info.IsDir() {
			t.Errorf("the seeded root %s did not survive a copy of the files alone (err %v)", r.root, err)
		}
	}
}

// TestInitWorksThroughALinkedInstance: an instance directory that is a
// symbolic link to a directory outside the repository (shared or synced
// storage, the layout ADR 0001 keeps working) is initialised where the link
// points: a fresh init succeeds and the database and every seeded root's
// keeper land behind the link.
func TestInitWorksThroughALinkedInstance(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, instanceDir)); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatalf("a fresh init through a linked instance must succeed: %v", err)
	}
	if !exists(filepath.Join(outside, dbFile)) {
		t.Error("the database was not built behind the link")
	}
	for _, r := range defaultRoots {
		rel := strings.TrimPrefix(r.root, instanceDir+"/")
		if !exists(filepath.Join(outside, rel, RootKeeper)) {
			t.Errorf("the seeded root %s has no keeper behind the link", r.root)
		}
	}
}

// TestInitWritesTheIgnoreFileBeforeTheDatabase: the instance's ignore file
// is the database's only protection from a blanket `git add`, so it lands
// before the database is built. With a directory where a hook belongs, init
// fails after the database exists — and the ignore file is already there.
func TestInitWritesTheIgnoreFileBeforeTheDatabase(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, hooksDir, "pre-commit"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := writeScaffold(context.Background(), root, false); err == nil {
		t.Fatal("init must fail when a directory sits where a hook belongs")
	}
	if _, err := os.Stat(filepath.Join(root, instanceDir, dbFile)); err != nil {
		t.Fatalf("the fixture must fail after the database is built: %v", err)
	}
	tmpl, err := templates.ReadFile("templates/gitignore")
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, IgnoreFile); got != string(tmpl) {
		t.Fatalf("a failed init left %s without the template:\n%q", IgnoreFile, got)
	}
}

// TestInitNeverWritesThroughALinkedIgnoreFile: a symbolic link at the
// instance's ignore file — a tracked one arrives with every clone — makes
// init refuse, fresh or forced, with the path named, and the link's target
// outside the instance keeps its bytes. A refused fresh init builds no
// database.
func TestInitNeverWritesThroughALinkedIgnoreFile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	victim := filepath.Join(t.TempDir(), "victim")
	const kept = "VICTIM\n"
	if err := os.WriteFile(victim, []byte(kept), 0o600); err != nil {
		t.Fatal(err)
	}
	link := func(root string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(IgnoreFile))
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, path); err != nil {
			t.Skipf("symbolic links are unavailable here: %v", err)
		}
	}

	fresh := t.TempDir()
	if err := os.MkdirAll(filepath.Join(fresh, instanceDir), 0o750); err != nil {
		t.Fatal(err)
	}
	link(fresh)
	var nr *notRegularError
	if err := writeScaffold(ctx, fresh, false); !errors.As(err, &nr) {
		t.Fatalf("a fresh init over a linked ignore file must refuse with notRegularError, got %v", err)
	}
	if !strings.Contains(nr.Error(), IgnoreFile) {
		t.Fatalf("the refusal must name the path: %q", nr.Error())
	}
	// The verb turns it into a coded refusal, exit 1, whose message names the
	// repair that works on an existing tracker too.
	var coded *cli.CodedError
	if err := refusal(nr); !errors.As(err, &coded) || coded.Code != "not-regular" || coded.Status != 1 {
		t.Fatalf("the refusal must reach the caller as code not-regular, exit 1; got %#v", err)
	}
	if !strings.Contains(coded.Message, "strk init --force") {
		t.Fatalf("the refusal must name strk init --force as the repair: %q", coded.Message)
	}
	if exists(filepath.Join(fresh, instanceDir, dbFile)) {
		t.Fatal("a refused fresh init built a database")
	}

	tracked := t.TempDir()
	if err := writeScaffold(ctx, tracked, false); err != nil {
		t.Fatal(err)
	}
	link(tracked)
	if err := writeScaffold(ctx, tracked, true); !errors.As(err, &nr) {
		t.Fatalf("init --force over a linked ignore file must refuse with notRegularError, got %v", err)
	}
	if got, err := os.ReadFile(victim); err != nil || string(got) != kept {
		t.Fatalf("init wrote through the link: %q (%v)", got, err)
	}
}

// TestInitLeavesAnExistingKeeperAlone: a refused fresh init has already made
// the seeded roots and their keepers, so the repair its refusal names runs
// init again over keepers that are there. That run succeeds, and a keeper it
// finds keeps its bytes.
func TestInitLeavesAnExistingKeeperAlone(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, instanceDir), 0o750); err != nil {
		t.Fatal(err)
	}
	ignore := filepath.Join(root, filepath.FromSlash(IgnoreFile))
	if err := os.Symlink(filepath.Join(t.TempDir(), "victim"), ignore); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	var nr *notRegularError
	if err := writeScaffold(context.Background(), root, false); !errors.As(err, &nr) {
		t.Fatalf("the fixture's init must refuse with notRegularError, got %v", err)
	}
	for _, r := range defaultRoots {
		if !exists(filepath.Join(root, r.root, RootKeeper)) {
			t.Fatalf("the refused init must leave the keeper of %s behind for this fixture", r.root)
		}
	}
	const kept = "kept\n"
	first := filepath.Join(defaultRoots[0].root, RootKeeper)
	writeFile(t, root, first, kept)
	// The repair the refusal names: remove the link, run strk init --force.
	if err := os.Remove(ignore); err != nil {
		t.Fatal(err)
	}
	if err := writeScaffold(context.Background(), root, true); err != nil {
		t.Fatalf("init over the keepers a refused init left must succeed: %v", err)
	}
	for _, r := range defaultRoots {
		if info, err := os.Lstat(filepath.Join(root, r.root, RootKeeper)); err != nil || !info.Mode().IsRegular() {
			t.Errorf("the seeded root %s must still hold a regular %s (err %v)", r.root, RootKeeper, err)
		}
	}
	if got := readFile(t, root, first); got != kept {
		t.Errorf("init rewrote the keeper it found at %s: %q", first, got)
	}
}

// TestInitLeavesALinkAtAKeeperAlone: a symbolic link at a keeper's own name
// is left as it is. A fresh init over it succeeds and writes nothing through
// it, so the file the link names outside the instance is never created.
func TestInitLeavesALinkAtAKeeperAlone(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dir := filepath.Join(root, defaultRoots[0].root)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "outside")
	keeper := filepath.Join(dir, RootKeeper)
	if err := os.Symlink(target, keeper); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatalf("a fresh init over a link at a keeper's name must succeed: %v", err)
	}
	if info, err := os.Lstat(keeper); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("init replaced the link at %s (err %v)", keeper, err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Errorf("init wrote through the link at a keeper's name to %s (lstat err = %v)", target, err)
	}
}

// assertRefusal holds the verb's mapping of one of init's refusals: the
// token a script keys on, and exit status 1, the status of a call that was
// understood and correctly denied.
func assertRefusal(t *testing.T, err error, code string) {
	t.Helper()
	var coded *cli.CodedError
	if got := refusal(err); !errors.As(got, &coded) || coded.Code != code || coded.Status != 1 {
		t.Fatalf("the refusal must reach the caller as code %s, exit 1; got %#v", code, got)
	}
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestPrivacyContentPublishesToDumpAndState covers INV-484: user-authored
// content — here a local path, the documented leak — appears verbatim in
// the published surfaces (dump.sql and STATE.md), which is what the privacy
// warning exists to make agents expect. The append-only worklog/events
// tables mean it also persists; --force below regenerates the surfaces from
// the DB without dropping it.
func TestPrivacyContentPublishesToDumpAndState(t *testing.T) {
	t.Parallel()
	const secret = "/Users/someone/private/notes.md"
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	const insTask = `INSERT INTO tasks (title, status, created_at, updated_at) VALUES (?, 'OPEN', 'd', 'd')`
	const insEvent = `INSERT INTO events (at, entity, event, detail) VALUES ('2020-01-01T00:00:00Z','#1','set-status',?)`
	execOn(t, root, insTask, "see "+secret)
	execOn(t, root, insEvent, "ref "+secret)
	// Refresh the derived surfaces from the DB.
	if err := writeScaffold(context.Background(), root, true); err != nil {
		t.Fatal(err)
	}
	if dump := readFile(t, root, filepath.Join(instanceDir, dumpFile)); !strings.Contains(dump, secret) {
		t.Error("INV-484: a local path in a task title is published to dump.sql")
	}
	if st := readFile(t, root, filepath.Join(instanceDir, stateFile)); !strings.Contains(st, secret) {
		t.Error("INV-484: a local path in an event detail is published to STATE.md")
	}
}

// TestTaskStoryCorrelationIsSchematic covers INV-475 as schema v3 turned
// it: the task↔story correspondence was conventional (shared epic + prose)
// until amendment `tasks-carry-their-story` gave `tasks` a `story` column
// bound to `stories(epic, id)` together with `epic`. A fresh instance must
// carry that column and that pair foreign key, so a task's story is a fact
// of the data model rather than of its note.
func TestTaskStoryCorrelationIsSchematic(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	db, err := schema.Open(filepath.Join(root, instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var col int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM pragma_table_info('tasks') WHERE name = 'story'`).Scan(&col); err != nil {
		t.Fatal(err)
	}
	if col != 1 {
		t.Fatal("INV-475: tasks has no 'story' column — the task↔story link is not schematic")
	}
	var fk int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM pragma_foreign_key_list('tasks')
		 WHERE "table" = 'stories' AND "from" = 'story' AND "to" = 'id'`).Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Fatal("INV-475: tasks.story is not bound to stories(epic, id)")
	}
}

// TestNoConfigFileReader covers INV-545's second clause: no code path reads
// a config file. Configuration lives only in meta rows edited via `config`;
// a stray config-file reader would reintroduce the file the design forbids.
func TestNoConfigFileReader(t *testing.T) {
	t.Parallel()
	forbidden := []string{
		"config.toml", "config.json", "config.yaml", "config.yml",
		".selftracked/config", "selftracked.toml",
	}
	roots := []string{"../../internal", "../../cmd"}
	for _, r := range roots {
		err := filepath.WalkDir(r, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, tok := range forbidden {
				if strings.Contains(string(b), tok) {
					t.Errorf("INV-545: %s references a config-file path %q — configuration must live in meta only", p, tok)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestInitWritesInsideTheInstanceOnly is §9 stage 4 as a walk: after a
// fresh init every file under the repository root lies inside
// .selftracked/, STATE.md included (§9 stage 5, task #423). A new write
// outside the instance fails here by name.
func TestInitWritesInsideTheInstanceOnly(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	for _, rel := range walkFiles(t, root) {
		if strings.HasPrefix(rel, instanceDir+"/") {
			continue
		}
		t.Errorf("init wrote %s outside %s/", rel, instanceDir)
	}
}

// initOutput runs the verb in dir (run hardcodes "."), returning stdout.
// t.Chdir excludes t.Parallel, which is why the run-level cases below are
// serial.
func initOutput(t *testing.T, dir string, jsonMode bool) string {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	if err := run(&cli.Env{Stdout: &out, Stderr: &errOut, JSON: jsonMode}, false); err != nil {
		t.Fatalf("init: %v", err)
	}
	return out.String()
}

// TestInitJSONPreservedIsAnEmptyArray is TC-SCAF-51: the field is always
// present and is an empty array, never null — a consumer indexes it without
// a nil branch — and, since the narrowed init writes into no adopter-owned
// file, it is empty on every run.
func TestInitJSONPreservedIsAnEmptyArray(t *testing.T) {
	out := initOutput(t, t.TempDir(), true)
	if !strings.Contains(strings.ReplaceAll(out, " ", ""), `"preserved":[]`) {
		t.Errorf("init --json on a fresh repo did not emit an empty preserved array:\n%s", out)
	}
}

// TestInitTextQuietRunPrintsNoPreservedLine is TC-SCAF-52 at the verb: the
// output is the lines init always prints — the journal line among them
// (#422) — and no preserved line, which the narrowed init never has a
// reason to print.
func TestInitTextQuietRunPrintsNoPreservedLine(t *testing.T) {
	out := initOutput(t, t.TempDir(), false)
	if strings.Contains(out, "preserved") {
		t.Errorf("a fresh init printed a preserved line:\n%s", out)
	}
	// Byte-identity, not the absence of one word: the two lines init printed
	// before the amendment and nothing after them. The second is
	// machine-dependent (takeover advice vs chaining recipe), so it comes
	// from the helper the verb itself calls, on the root initOutput left the
	// process in.
	want := "initialized selftracked in .selftracked/ — run strk verify\n" +
		hookActivation(context.Background(), ".") + "\n" + journalLine + "\n" + singleWriterLine + "\n"
	if out != want {
		t.Errorf("the quiet run's stdout is not byte-identical to its pre-amendment shape:\ngot  %q\nwant %q", out, want)
	}
}
