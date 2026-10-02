package scaffold

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
)

var updateGolden = flag.Bool("update-golden", false, "regenerate the init golden files")

const goldenDir = "testdata/golden"

// dbFileRel is the one generated file excluded from golden comparison:
// db.sqlite's bytes are not deterministic across runs.
const dbFileRel = ".selftracked/db.sqlite"

// TestInitGolden regenerates every deterministic artifact `init` writes and
// compares it byte-for-byte to a tracked golden copy. The golden files ARE
// the review surface for what a fresh tracker ships; -update-golden
// regenerates them FROM the code (never hand-edit them to match).
func TestInitGolden(t *testing.T) {
	root := t.TempDir()
	if _, err := writeScaffold(context.Background(), root, false); err != nil {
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
	if _, err := writeScaffold(context.Background(), root, false); err != nil {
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
	if _, err := writeScaffold(ctx, root, false); err != nil {
		t.Fatal(err)
	}
	execOn(t, root, `INSERT INTO tasks (title, status, created_at, updated_at) VALUES ('keep me','OPEN','d','d')`)

	var ee *existsError
	if _, err := writeScaffold(ctx, root, false); !errors.As(err, &ee) {
		t.Fatalf("second init without --force must refuse with existsError, got %v", err)
	}
	if _, err := writeScaffold(ctx, root, true); err != nil {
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
	if _, err := writeScaffold(context.Background(), root, false); !errors.As(err, &ce) {
		t.Fatalf("init on a clone must refuse with cloneError, got %v", err)
	}
	if _, err := writeScaffold(context.Background(), root, true); !errors.As(err, &ce) {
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

// TestInitDoesNotClobberAdopterFiles covers the adoption posture: an
// existing AGENTS.md / .claude settings and a populated .gitignore survive.
func TestInitDoesNotClobberAdopterFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, root, "AGENTS.md", "MY OWN AGENTS FILE\n")
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".claude/settings.json", "{\"mine\":true}\n")
	writeFile(t, root, ".gitignore", "node_modules/\n")
	preserved, err := writeScaffold(context.Background(), root, false)
	if err != nil {
		t.Fatal(err)
	}
	// The rule firing is reported, not just obeyed (amendment
	// `init-names-what-it-preserved`): the two planted targets come back in
	// staticFiles order, and nothing else does.
	if want := []string{agentsTarget, settingsTarget}; !slices.Equal(preserved, want) {
		t.Fatalf("preserved list = %q, want %q", preserved, want)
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
	// The instance's file is the tool's own, as the hooks are: a forced
	// init writes it whole again, so a hand edit does not survive, and the
	// root file stays untouched on that path too. By now every generated
	// document exists, so --force preserves them all — the rule is the same
	// rule on both paths.
	writeFile(t, root, IgnoreFile, "hand edit\n")
	again2, err := writeScaffold(context.Background(), root, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(again2) != len(staticFiles) {
		t.Fatalf("forced re-init preserved %d of %d generated documents: %q", len(again2), len(staticFiles), again2)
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
	if _, err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("init created a root .gitignore (stat err = %v)", err)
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
	if _, err := writeScaffold(context.Background(), root, false); err != nil {
		t.Fatal(err)
	}
	const insTask = `INSERT INTO tasks (title, status, created_at, updated_at) VALUES (?, 'OPEN', 'd', 'd')`
	const insEvent = `INSERT INTO events (at, entity, event, detail) VALUES ('2020-01-01T00:00:00Z','#1','set-status',?)`
	execOn(t, root, insTask, "see "+secret)
	execOn(t, root, insEvent, "ref "+secret)
	// Refresh the derived surfaces from the DB.
	if _, err := writeScaffold(context.Background(), root, true); err != nil {
		t.Fatal(err)
	}
	if dump := readFile(t, root, filepath.Join(instanceDir, dumpFile)); !strings.Contains(dump, secret) {
		t.Error("INV-484: a local path in a task title is published to dump.sql")
	}
	if st := readFile(t, root, stateFile); !strings.Contains(st, secret) {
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
	if _, err := writeScaffold(context.Background(), root, false); err != nil {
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

// TestInitOnAFreshRepoPreservesNothing is the quiet run (TC-SCAF-52): with
// no generated document present there is nothing to name, so the list init
// hands back is empty and the verb prints no extra line.
func TestInitOnAFreshRepoPreservesNothing(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	preserved, err := writeScaffold(context.Background(), root, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(preserved) != 0 {
		t.Fatalf("a fresh init preserved %q; nothing existed to preserve", preserved)
	}
}

// TestPreservedNoticeNamesEveryPath is TC-SCAF-49: the notice names every
// preserved path and stays a plain one-liner when the settings file is not
// among them — the consequence text belongs to that one skip only.
func TestPreservedNoticeNamesEveryPath(t *testing.T) {
	t.Parallel()
	got := preservedNotice([]string{agentsTarget, workReadme})
	for _, want := range []string{agentsTarget, workReadme} {
		if !strings.Contains(got, want) {
			t.Errorf("the notice does not name %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "SessionStart") {
		t.Errorf("the notice carries the settings consequence with no settings file preserved:\n%s", got)
	}
	if strings.Count(got, "\n") != 0 {
		t.Errorf("the notice is not a single line:\n%s", got)
	}
}

// TestPreservedNoticeCarriesTheSettingsRecipe is TC-SCAF-50: when
// .claude/settings.json is preserved the notice states the consequence and
// prints the SessionStart entry to add — and that entry is the template's own
// `hooks.SessionStart` value, so the printed recipe cannot drift from what a
// clean init would have installed.
func TestPreservedNoticeCarriesTheSettingsRecipe(t *testing.T) {
	t.Parallel()
	got := preservedNotice([]string{agentsTarget, settingsTarget})
	for _, want := range []string{
		"SessionStart hook was NOT installed",
		"prime will not reach",
		settingsTarget,
		`Add this entry to the "hooks" object of `,
		`    "SessionStart": `,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("the notice is missing %q:\n%s", want, got)
		}
	}

	// What is printed is the SessionStart MEMBER, so a literal paste adds no
	// second top-level "hooks" key — which JSON tooling resolves by keeping
	// the last occurrence, discarding the adopter's own hooks entries.
	_, obj, ok := strings.Cut(got, `    "SessionStart": `)
	if !ok {
		t.Fatalf("no SessionStart entry in the notice:\n%s", got)
	}
	var printed any
	if err := json.Unmarshal([]byte(obj), &printed); err != nil {
		t.Fatalf("the printed SessionStart entry is not valid JSON (%v):\n%s", err, obj)
	}
	if top, isObject := printed.(map[string]any); isObject {
		if _, carriesHooks := top["hooks"]; carriesHooks {
			t.Errorf("the printed entry carries a top-level \"hooks\" key; pasting it shadows the incumbent one:\n%s", obj)
		}
	}
	// The printed entry, parsed back, must equal the template's own.
	raw, err := os.ReadFile(filepath.Join("templates", "claude_settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tmpl struct {
		Hooks struct {
			SessionStart json.RawMessage `json:"SessionStart"` //nolint:tagliatelle // Claude Code's key is PascalCase, not ours
		} `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &tmpl); err != nil {
		t.Fatal(err)
	}
	var want any
	if err := json.Unmarshal(tmpl.Hooks.SessionStart, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(printed, want) {
		t.Errorf("the printed SessionStart entry differs from the template's:\ngot  %#v\nwant %#v", printed, want)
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

// TestInitJSONNamesThePreservedSettingsFile is TC-SCAF-51's populated half:
// the machine arm carries the same fact the text arm warns about.
func TestInitJSONNamesThePreservedSettingsFile(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, settingsTarget, "{\"mine\":true}\n")
	var doc struct {
		Preserved []string `json:"preserved"`
	}
	out := initOutput(t, root, true)
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("init --json emitted invalid JSON (%v):\n%s", err, out)
	}
	if want := []string{settingsTarget}; !slices.Equal(doc.Preserved, want) {
		t.Errorf("preserved = %q, want %q", doc.Preserved, want)
	}
}

// TestInitJSONPreservedIsAnEmptyArray is TC-SCAF-51's quiet half: the field
// is always present and is an empty array, never null — a consumer indexes
// it without a nil branch.
func TestInitJSONPreservedIsAnEmptyArray(t *testing.T) {
	out := initOutput(t, t.TempDir(), true)
	if !strings.Contains(strings.ReplaceAll(out, " ", ""), `"preserved":[]`) {
		t.Errorf("init --json on a fresh repo did not emit an empty preserved array:\n%s", out)
	}
}

// TestInitTextQuietRunPrintsNoPreservedLine is TC-SCAF-52 at the verb: with
// nothing preserved the output keeps its pre-amendment shape.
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
		hookActivation(context.Background(), ".") + "\n"
	if out != want {
		t.Errorf("the quiet run's stdout is not byte-identical to its pre-amendment shape:\ngot  %q\nwant %q", out, want)
	}
}

// TestInitTextNamesThePreservedFile is TC-SCAF-49 at the verb: one planted
// document, one additional line naming it, on the same stream and exit 0.
func TestInitTextNamesThePreservedFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, agentsTarget, "MY OWN AGENTS FILE\n")
	out := initOutput(t, root, false)
	want := "preserved existing files (never overwritten): " + agentsTarget
	if !strings.Contains(out, want) {
		t.Errorf("stdout does not carry %q:\n%s", want, out)
	}
	if strings.Contains(out, "SessionStart") {
		t.Errorf("the settings consequence printed with no settings file preserved:\n%s", out)
	}
}
