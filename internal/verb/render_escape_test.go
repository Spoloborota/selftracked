package verb_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/verb"
)

// §11.1's text-mode render escape, one test per site family (amendment
// `text-mode-shows-the-rune-instead-of-obeying-it`, tasks #183 and #198).
// One combined assertion would pass with fifteen of seventeen sites
// unpatched, which is the "fork the convention mid-class" failure two landed
// amendments named, so every family is proved separately here.
//
// The tests live in the EXTERNAL test package: internal/load imports
// internal/verb, so the in-package tests cannot reach the loader the
// crafted-dump fixture needs.
//
// Every hostile value is built from an ESCAPED literal. No tracked file in
// this repository stores the runes the rule exists to keep out of a
// terminal, so a diff, a `cat` or a CI log cannot re-emit them.
const (
	// rtlOverride is §6.1's half of the set: admitted by every write door,
	// because one visible rune makes the whole value text.
	rtlOverride = "\u202e"
	// escControl and delControl are §8.1's half: refused at every write
	// door, so a crafted dump or raw SQL is the only route to them.
	escControl = "\x1b"
	delControl = "\x7f"
)

const (
	escInstanceDir = ".selftracked"
	escDatabase    = "db.sqlite"
	escEpic        = "zz-epic"
	escClass       = "zzclass"
)

// escSeed is one lawful-shaped tracker with a member of the escaped set in
// every prose column the seventeen-site inventory reaches. It is seated by
// raw SQL, the second provenance R17's own text names for state no write
// door saw; the crafted-dump route is exercised by TC-REG-45 below.
var escSeed = []string{
	`INSERT INTO path_dictionary (class, scope, root, ephemeral, note) VALUES ` +
		`('` + escClass + `', '', 'work/zz', 1, 'dict ` + escControl + ` note')`,
	`INSERT INTO epics (slug, goal, status, created_at) VALUES ` +
		`('` + escEpic + `', 'goal ` + rtlOverride + ` x', 'ACTIVE', '2026-01-02T00:00:00Z` + escControl + `')`,
	`INSERT INTO epic_criteria (epic, seq, criterion, commits) VALUES ` +
		`('` + escEpic + `', 1, 'criterion ` + rtlOverride + ` text', 'legacy: why ` + rtlOverride + ` here')`,
	`INSERT INTO stories (epic, id, title, status, dod) VALUES ` +
		`('` + escEpic + `', 'S1', 'story ` + rtlOverride + ` title', 'PLANNED', ` +
		`'dod ` + escControl + ` d ` + delControl + ` e')`,
	`INSERT INTO worklog (epic, seq, story, date, state, commits, note) VALUES ` +
		`('` + escEpic + `', 1, 'S1', '2026-01-02', 'IN-PROGRESS', ` +
		`'abc` + escControl + `def', 'worklog ` + rtlOverride + ` note')`,
	`INSERT INTO artifacts (class, scope, relpath) VALUES ` +
		`('` + escClass + `', '', 'zz` + rtlOverride + `-art.md')`,
	`INSERT INTO epic_artifacts (epic, artifact, role, note) VALUES ('` + escEpic + `', 1, 'evidence', ` +
		`'epic ` + delControl + ` link')`,
	`INSERT INTO story_artifacts (epic, story, artifact, role, note) VALUES ('` + escEpic + `', 'S1', 1, ` +
		`'grounding', 'story ` + rtlOverride + ` link')`,
	`INSERT INTO tasks (id, title, status, status_note, created_at, updated_at) VALUES ` +
		`(1, 'fix` + rtlOverride + `gpj.exe', 'OPEN', 'note ` + escControl + ` here', ` +
		`'2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z')`,
	`INSERT INTO tasks (id, title, status, created_at, updated_at) VALUES ` +
		`(2, 'a lawful title > here', 'OPEN', '2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z')`,
	`INSERT INTO task_artifacts (task, artifact, role, note) VALUES (1, 1, 'evidence', ` +
		`'task ` + escControl + ` link')`,
	`INSERT INTO task_links (from_task, to_task, type, note) VALUES ` +
		`(1, 2, 'relates', 'link ` + escControl + ` note')`,
	`INSERT INTO events (at, entity, event, detail) VALUES ` +
		`('2026-01-02T00:00:00Z', '#1', 'create', 'detail ` + escControl + ` here')`,
}

// escTracker creates a scratch instance in the test's own working directory
// and seeds it. It returns the instance directory.
func escTracker(t *testing.T, seed ...string) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	// A git repository, because a runnable criterion is approved through
	// the record in the git common directory (§6.2).
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init %s: %v\n%s", dir, err, out)
	}
	inst := filepath.Join(dir, escInstanceDir)
	if err := os.MkdirAll(inst, 0o750); err != nil {
		t.Fatal(err)
	}
	db, err := schema.Open(filepath.Join(inst, escDatabase))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range seed {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			_ = db.Close()
			t.Fatalf("seed %q: %v", stmt, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	escRegen(t, inst)

	return inst
}

// escRegen rewrites the tracked pair from what the database holds, so §8.4's
// divergence guard sees the dump the database actually carries.
func escRegen(t *testing.T, inst string) {
	t.Helper()

	db, err := schema.Open(filepath.Join(inst, escDatabase))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := dump.WriteFiles(inst, text); err != nil {
		t.Fatal(err)
	}
}

// escRun dispatches one invocation through the real registry — the closed
// verb set of Verbs(), registered exactly as main registers it — and returns
// stdout. The path under test is the CLI's, not a hand-called helper.
func escRun(t *testing.T, argv ...string) string {
	t.Helper()

	out, _ := escRunBoth(t, argv...)

	return out
}

// escRunBoth is escRun returning stdout and stderr both, for a verb whose
// stderr carries a sink of its own.
func escRunBoth(t *testing.T, argv ...string) (string, string) {
	t.Helper()

	reg := &cli.Registry{}
	for _, v := range verb.Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}
	var out, errOut strings.Builder
	if code := cli.Run(reg, &cli.Env{Stdout: &out, Stderr: &errOut}, argv); code != 0 {
		t.Fatalf("%v exited %d: %s", argv, code, errOut.String())
	}

	return out.String(), errOut.String()
}

// escWants asserts every wanted substring is present in the render.
func escWants(t *testing.T, argv []string, got string, want ...string) {
	t.Helper()

	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%v: want %q in:\n%s", argv, w, got)
		}
	}
}

// escNoRaw is the assertion the substrings cannot make: not one member of
// the escaped set survived anywhere in the render. It is called only on
// surfaces whose every stored span is in the rule's class.
func escNoRaw(t *testing.T, argv []string, got string) {
	t.Helper()

	for _, r := range got {
		if (r < 0x20 && r != '\n') || r == 0x7f || r == 0x2028 || r == 0x2029 ||
			r == []rune(rtlOverride)[0] {
			t.Errorf("%v: the render still carries U+%04X raw:\n%s", argv, r, got)

			return
		}
	}
}

// TestShowEscapesTheTaskSpans (TC-TASK-202) is sites 1 and 2: the headline
// title and the `note:` line a `show <task>` prints.
func TestShowEscapesTheTaskSpans(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"show", "#1"}
	got := escRun(t, argv...)
	escWants(t, argv, got,
		`#1 fix\u{202E}gpj.exe [OPEN]`,
		`note: note \u{1B} here`)
	escNoRaw(t, argv, got)
}

// TestShowEscapesALineSeparatorAnOrdinaryDoorAdmits (TC-TASK-202's
// line-separator leg) is the assertion that the single-line invariant is
// enforced at the SINK and not assumed at a door: `U+2028` passes every
// write door — it is below neither U+0020 nor U+007F and it is not `Cf` —
// so it is admitted at exit 0, stored verbatim, and must render as its
// escape on one line.
func TestShowEscapesALineSeparatorAnOrdinaryDoorAdmits(t *testing.T) {
	inst := escTracker(t)
	title := "fix\u2028gpj.exe"
	escRun(t, "create", "--title", title)

	argv := []string{"show", "#1"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `#1 fix\u{2028}gpj.exe [`)
	escNoRaw(t, argv, got)
	if n := strings.Count(got, "\n"); n != 1 {
		t.Errorf("the headline must stay ONE line; the render broke into %d", n+1)
	}
	stored, err := os.ReadFile(filepath.Join(inst, "dump.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stored), title) {
		t.Fatal("the dump must carry the line separator verbatim: no door refuses it")
	}
}

// TestListEscapesTheTitleAndLeavesLawfulRowsAlone (TC-TASK-203) is site 8,
// reached by both `list` and `ready`. The lawful row is the negative
// control: a value with no member of the set renders byte-identically to
// what it rendered before this amendment, `>` included.
func TestListEscapesTheTitleAndLeavesLawfulRowsAlone(t *testing.T) {
	escTracker(t, escSeed...)
	for _, v := range []string{"list", "ready"} {
		argv := []string{v}
		got := escRun(t, argv...)
		escWants(t, argv, got,
			`#1 fix\u{202E}gpj.exe [OPEN]`,
			"#2 a lawful title > here [OPEN]")
		if strings.Contains(got, `\>`) || strings.Contains(got, `\u{3E}`) {
			t.Errorf("%s escaped a rune outside the set", v)
		}
		escNoRaw(t, argv, got)
	}
}

// TestEpicShowEscapesEverySection (TC-EPIC-177) is sites 3, 4 and 9 — the
// headline goal, the `created_at` anchor, and the four SQL-composed section
// lines `epic show` prints. The artifacts sub-row is the leg that proves the
// composed-line reading of site 9: the relpath is an identifier half of an
// in-class line and is escaped along with the prose. The `commits:` line
// printed under a criterion is escaped on its own: a `legacy: <why>` value is
// free text, and the `--commits` door admits a bidi override in it.
func TestEpicShowEscapesEverySection(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"epic", "show", escEpic}
	got := escRun(t, argv...)
	escWants(t, argv, got,
		`epic:`+escEpic+` [ACTIVE] goal \u{202E} x`,
		`created_at: 2026-01-02T00:00:00Z\u{1B}`,
		`stories: S1 [PLANNED] story \u{202E} title`+"\n"+
			`  artifacts: `+escClass+`:zz\u{202E}-art.md (grounding) — story \u{202E} link`,
		`criteria: 1 [open] criterion \u{202E} text`+"\n"+
			`  commits: legacy: why \u{202E} here`,
		`artifacts: `+escClass+`:zz\u{202E}-art.md (evidence)`,
		`worklog: 1 S1 IN-PROGRESS abc\u{1B}def worklog \u{202E} note`)
	escNoRaw(t, argv, got)

	// `show epic:SLUG` and `epic list` inherit sites 3 and 4; `show
	// epic:SLUG`'s artifact lines are TestShowEscapesTheArtifactLines'.
	for _, a := range [][]string{{"show", "epic:" + escEpic}, {"epic", "list"}} {
		escWants(t, a, escRun(t, a...), `epic:`+escEpic+` [ACTIVE] goal \u{202E} x`)
	}
	argv = []string{"show", "epic:" + escEpic}
	escWants(t, argv, escRun(t, argv...), `created_at: 2026-01-02T00:00:00Z\u{1B}`)
}

// TestShowEscapesTheArtifactLines (TC-ART-57): the `artifacts:` lines `show`
// prints for a task and an epic pass the text-mode escape whole, identifier
// and link note alike. The text-mode amendment left this Go-composed list as
// its residue while it carried identifiers only; `link-carries-a-note` then
// appended the link's stored prose note, which §11.1 obliges to escape.
func TestShowEscapesTheArtifactLines(t *testing.T) {
	escTracker(t, escSeed...)
	for _, c := range []struct {
		argv []string
		want string
	}{
		{[]string{"show", "#1"}, `artifacts: ` + escClass + `:zz\u{202E}-art.md (evidence) — task \u{1B} link`},
		{[]string{"show", "epic:" + escEpic}, `artifacts: ` + escClass + `:zz\u{202E}-art.md (evidence) — epic \u{7F} link`},
	} {
		got := escRun(t, c.argv...)
		escWants(t, c.argv, got, c.want)
		escNoRaw(t, c.argv, got)
	}
}

// TestShowStoryEscapesItsFieldsAndEpisodes (TC-STORY-113) is sites 5, 6 and
// 7: the headline title, the `dod` field line — the one `LABEL: VALUE` field
// schema v3 left the story, carrying the `U+007F` leg `produces` used to —
// the story's artifact line with its link note (amendment
// `link-and-show-take-a-story-reference`), and the episode row's commits and
// note.
func TestShowStoryEscapesItsFieldsAndEpisodes(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"show", "epic:" + escEpic + "/S1"}
	got := escRun(t, argv...)
	escWants(t, argv, got,
		`epic:`+escEpic+`/S1 [PLANNED] story \u{202E} title`,
		`dod: dod \u{1B} d \u{7F} e`,
		`artifacts: `+escClass+`:zz\u{202E}-art.md (grounding) — story \u{202E} link`,
		`1 2026-01-02 IN-PROGRESS abc\u{1B}def worklog \u{202E} note`)
	escNoRaw(t, argv, got)
}

// TestShowEscapesAStoryIdentifier covers the two text-mode sinks a stored
// story id reaches: the `story:` token of `show <task>`'s headline and the
// `linked:` line of `show <artifact>`'s reverse lookup. The stories CHECK
// bounds only the id's prefix, so an id carrying a control byte is storable;
// no write door admits one, so it is planted by raw SQL, every other stored
// value lawful.
func TestShowEscapesAStoryIdentifier(t *testing.T) {
	hostile := "S1" + escControl + "[31m"
	escTracker(t,
		`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES ('`+escClass+`', '', 'work/zz', 1)`,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES `+
			`('`+escEpic+`', 'a lawful goal', 'ACTIVE', '2026-01-02T00:00:00Z')`,
		`INSERT INTO stories (epic, id, title) VALUES ('`+escEpic+`', '`+hostile+`', 'a lawful story')`,
		`INSERT INTO tasks (id, title, status, epic, story, created_at, updated_at) VALUES `+
			`(1, 'a lawful title', 'OPEN', '`+escEpic+`', '`+hostile+`', `+
			`'2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z')`,
		`INSERT INTO artifacts (class, scope, relpath) VALUES ('`+escClass+`', '', 'zz-story.md')`,
		`INSERT INTO story_artifacts (epic, story, artifact, role) VALUES `+
			`('`+escEpic+`', '`+hostile+`', 1, 'grounding')`)

	argv := []string{"show", "#1"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `#1 a lawful title [OPEN] epic:`+escEpic+` story:S1\u{1B}[31m`)
	escNoRaw(t, argv, got)

	argv = []string{"show", escClass + ":zz-story.md"}
	got = escRun(t, argv...)
	escWants(t, argv, got, `linked: epic:`+escEpic+`/S1\u{1B}[31m:grounding`)
	escNoRaw(t, argv, got)
}

// TestStoredIdentifiersAndTimesAreEscaped is the sinks no test above reaches:
// the epic slug, the parked reason, a story id, an event time, a worklog date,
// a dictionary class and root, an artifact relpath and the tracker_branch
// value. No write door admits a control byte into any of them, so each is
// planted by raw SQL with every other stored value lawful, and each printed
// line has its own wanted substring: one escape dropped from the program fails
// here by name. The ready line needs an epic that is not ACTIVE, so it is read
// from a second tracker.
func TestStoredIdentifiersAndTimesAreEscaped(t *testing.T) {
	slug := "zz-slug" + escControl + "e"
	shownSlug := "zz-slug" + `\u{1B}` + "e"
	sid := "S2" + escControl + "[32m"
	shownSID := "S2" + `\u{1B}` + "[32m"
	parked := "later" + escControl + "p"
	shownParked := "later" + `\u{1B}` + "p"
	at := "2026-01-03T00:00:00Z" + escControl
	shownAt := "2026-01-03T00:00:00Z" + `\u{1B}`
	date := "2026-01-04" + escControl
	shownDate := "2026-01-04" + `\u{1B}`
	class := "zzclass" + escControl + "c"
	shownClass := "zzclass" + `\u{1B}` + "c"
	root := "work/zz" + escControl + "r"
	shownRoot := "work/zz" + `\u{1B}` + "r"
	relpath := "zz" + escControl + "-art.md"
	shownRelpath := "zz" + `\u{1B}` + "-art.md"
	branch := "zz" + escControl + "br"
	shownBranch := "zz" + `\u{1B}` + "br"

	active := []string{
		`INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES ` +
			`('` + class + `', '', '` + root + `', 1)`,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ` +
			`('` + slug + `', 'a lawful goal', 'ACTIVE', '2026-01-02T00:00:00Z')`,
		`INSERT INTO stories (epic, id, title, status) VALUES ` +
			`('` + slug + `', 'S1', 'a lawful story', 'PLANNED'), ` +
			`('` + slug + `', '` + sid + `', 'the ready story', 'READY')`,
		`INSERT INTO worklog (epic, seq, story, date, state) VALUES ` +
			`('` + slug + `', 1, 'S1', '` + date + `', 'IN-PROGRESS')`,
		`INSERT INTO tasks (id, title, status, parked, epic, created_at, updated_at) VALUES ` +
			`(1, 'a lawful title', 'OPEN', '` + parked + `', '` + slug + `', ` +
			`'2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z')`,
		`INSERT INTO artifacts (class, scope, relpath) VALUES ('` + class + `', '', '` + relpath + `')`,
		`INSERT INTO task_artifacts (task, artifact, role) VALUES (1, 1, 'evidence')`,
		`INSERT INTO events (at, entity, event, detail) VALUES ` +
			`('` + at + `', '#1', 'create', 'a lawful detail')`,
		`UPDATE meta SET value = '` + branch + `' WHERE key = 'tracker_branch'`,
	}
	escTracker(t, active...)

	// The task's epic token and its parked reason.
	argv := []string{"show", "#1"}
	got := escRun(t, argv...)
	escWants(t, argv, got,
		` epic:`+shownSlug,
		` parked:`+shownParked)
	escNoRaw(t, argv, got)

	// The epic headline, through both verbs that print it.
	for _, a := range [][]string{{"show", "epic:" + slug}, {"epic", "show", slug}} {
		got = escRun(t, a...)
		escWants(t, a, got, `epic:`+shownSlug+` [ACTIVE] a lawful goal`)
		escNoRaw(t, a, got)
	}

	// The story reference carries the hostile slug; the episode its date.
	argv = []string{"show", "epic:" + slug + "/S1"}
	got = escRun(t, argv...)
	escWants(t, argv, got,
		`epic:`+shownSlug+`/S1 [PLANNED] a lawful story`,
		`1 `+shownDate+` IN-PROGRESS`)
	escNoRaw(t, argv, got)

	// The artifact reference, the first line of its reverse lookup.
	argv = []string{"show", class + ":" + relpath}
	got = escRun(t, argv...)
	escWants(t, argv, got, shownClass+":"+shownRelpath+"\n  linked: #1:evidence")
	escNoRaw(t, argv, got)

	// The id after "next:" and the slug of the prime digest.
	argv = []string{"prime"}
	got = escRun(t, argv...)
	escWants(t, argv, got,
		`  `+shownSlug+` — a lawful goal`,
		` → next: `+shownSID+` [READY]`)
	escNoRaw(t, argv, got)

	// The event's time.
	argv = []string{"log", "#1"}
	got = escRun(t, argv...)
	escWants(t, argv, got, shownAt+` create a lawful detail`)
	escNoRaw(t, argv, got)

	// The dictionary row's token and root.
	argv = []string{"paths", "ls"}
	got = escRun(t, argv...)
	escWants(t, argv, got, shownClass+` -> `+shownRoot+` (ephemeral)`)
	escNoRaw(t, argv, got)

	// The configuration value.
	argv = []string{"config", "ls"}
	got = escRun(t, argv...)
	escWants(t, argv, got, `tracker_branch = `+shownBranch)
	escNoRaw(t, argv, got)

	// A ready task of an epic that is not ACTIVE names it.
	backlog := []string{
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ` +
			`('` + slug + `', 'a lawful goal', 'BACKLOG', '2026-01-02T00:00:00Z')`,
		`INSERT INTO tasks (id, title, status, epic, created_at, updated_at) VALUES ` +
			`(1, 'a lawful title', 'OPEN', '` + slug + `', ` +
			`'2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z')`,
	}
	escTracker(t, backlog...)
	argv = []string{"ready"}
	got = escRun(t, argv...)
	escWants(t, argv, got, `#1 a lawful title [OPEN] — epic `+shownSlug+` is BACKLOG`)
	escNoRaw(t, argv, got)
}

// TestPathsMoveEscapesTheOldRoot is the two lines of `paths move` that name
// the root the row held before the move: the note on stderr and the result on
// stdout. The class is lawful, since the verb's own door refuses a control byte
// in it, and the stored root carries one, planted by raw SQL.
func TestPathsMoveEscapesTheOldRoot(t *testing.T) {
	row := `INSERT INTO path_dictionary (class, scope, root, ephemeral) VALUES ` +
		`('` + escClass + `', '', 'work/zz` + escControl + `old', 1)`
	escTracker(t, row)

	argv := []string{"paths", "move", escClass, "work/elsewhere"}
	out, errOut := escRunBoth(t, argv...)
	shown := "work/zz" + `\u{1B}` + "old"
	escWants(t, argv, out, escClass+": "+shown+" -> work/elsewhere")
	escWants(t, argv, errOut, "note: files stayed at "+shown+";")
	escNoRaw(t, argv, out)
	escNoRaw(t, argv, errOut)
}

// TestLogEscapesTheEventDetail (TC-EVENT-50) is site 11.
func TestLogEscapesTheEventDetail(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"log", "#1"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `create detail \u{1B} here`)
	escNoRaw(t, argv, got)
}

// TestRelReadersEscapeTheEdgeNote (TC-TLINK-46) is site 10, reached by both
// `rel tree` and the `log`-side edge listing that shares the renderer.
func TestRelReadersEscapeTheEdgeNote(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"rel", "tree", "1"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `#1 relates #2 link \u{1B} note`)
	escNoRaw(t, argv, got)
}

// TestPathsLSEscapesTheDictionaryNote (TC-PATH-60) is site 12.
func TestPathsLSEscapesTheDictionaryNote(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"paths", "ls"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `dict \u{1B} note`)
	escNoRaw(t, argv, got)
}

// TestPrimeEscapesTheDigestAndLeavesJSONAlone (TC-OBS-133) is site 13 and
// the asymmetry that is the contract: the human digest escapes, and the
// `--json` payload carries the stored bytes unaltered.
func TestPrimeEscapesTheDigestAndLeavesJSONAlone(t *testing.T) {
	escTracker(t, escSeed...)
	argv := []string{"prime"}
	got := escRun(t, argv...)
	escWants(t, argv, got, escEpic+` — goal \u{202E} x`)
	escNoRaw(t, argv, got)

	var doc struct {
		EpicsActive []struct {
			Goal string `json:"goal"`
		} `json:"epics_active"`
	}
	if err := json.Unmarshal([]byte(escRun(t, "prime", "--json")), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.EpicsActive) != 1 || doc.EpicsActive[0].Goal != "goal "+rtlOverride+" x" {
		t.Fatalf("prime --json must carry the stored goal unaltered, got %+q", doc.EpicsActive)
	}
}

// TestJSONArmsCarryTheStoredBytes is the regression obligation every render
// row shares: the escape is a property of what a HUMAN surface prints, so
// no `--json` document changes. An escape that leaked into a payload would
// be a normalization, which this amendment explicitly is not.
func TestJSONArmsCarryTheStoredBytes(t *testing.T) {
	escTracker(t, escSeed...)
	for _, argv := range [][]string{
		{"show", "#1", "--json"},
		{"list", "--json"},
		{"epic", "show", escEpic, "--json"},
		{"show", "epic:" + escEpic + "/S1", "--json"},
		{"log", "#1", "--json"},
		{"rel", "tree", "1", "--json"},
		{"paths", "ls", "--json"},
	} {
		got := escRun(t, argv...)
		if strings.Contains(got, `\u{`) || strings.Contains(got, `\x{`) {
			t.Errorf("%v: a JSON document carries a render escape:\n%s", argv, got)
		}
		if !json.Valid([]byte(got)) {
			t.Errorf("%v: the payload is not one JSON document:\n%s", argv, got)
		}
	}
	// The stored bidi override reaches the payload as `encoding/json`'s own
	// rendering of it — raw, measured, and deliberately untouched here.
	var task struct {
		Title string `json:"title"`
		Note  string `json:"note"`
	}
	if err := json.Unmarshal([]byte(escRun(t, "show", "#1", "--json")), &task); err != nil {
		t.Fatal(err)
	}
	if task.Title != "fix"+rtlOverride+"gpj.exe" {
		t.Errorf("show --json altered the stored title: %+q", task.Title)
	}
	if task.Note != "note "+escControl+" here" {
		t.Errorf("show --json altered the stored note: %+q", task.Note)
	}
}

// TestCriteriaCheckEscapesItsLineAndStoresTheRune (TC-CRIT-89) is site 14:
// the per-criterion line `criteria check` composes and `epic close`'s
// condition (3) reports. The stored evidence is asserted UNCHANGED in the
// dump, which is what keeps this a render and not a normalization and keeps
// the boundary with #193 visible.
//
// The planted rune is §6.1's half of the set and not a control byte, and
// that is forced rather than chosen: since `the-evidence-sink-normalizes-
// what-it-captures` landed, the assembled evidence is asserted against
// §8.1's gate before it is written, so a C0 byte cannot be stored on this
// path at all. A load-seated control byte reaches the same line through the
// same wrapper.
func TestCriteriaCheckEscapesItsLineAndStoresTheRune(t *testing.T) {
	inst := escTracker(t)
	escRun(t, "epic", "create", escEpic, "--goal", "a lawful goal")
	escRun(t, "criteria", "add", escEpic, "--text", "$ true # fix"+rtlOverride+"gpj")

	argv := []string{"criteria", "check", escEpic}
	got := escRun(t, argv...)
	escWants(t, argv, got, `criterion 1: PASS`, `fix\u{202E}gpj`)
	escNoRaw(t, argv, got)

	stored, err := os.ReadFile(filepath.Join(inst, "dump.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stored), "fix"+rtlOverride+"gpj") {
		t.Fatal("the stored evidence must carry the rune verbatim: the sink renders, it does not normalize")
	}
}

// TestEpicCloseEscapesItsCheckLine (TC-CRIT-89, site 14's second reader)
// plants the same rune through the same `criteria add` door and drives it
// through `epic close`'s condition (3) report instead of a bare `criteria
// check`: the two verbs compose the per-criterion line through the same
// helper, and this is where that is proved rather than assumed.
func TestEpicCloseEscapesItsCheckLine(t *testing.T) {
	inst := escTracker(t)
	escRun(t, "epic", "create", escEpic, "--goal", "a lawful goal")
	escRun(t, "epic", "activate", escEpic)
	escRun(t, "story", "add", escEpic, "--title", "the first story")
	escRun(t, "story", "add", escEpic, "--title", "the second story")
	escRun(t, "story", "dissolve", escEpic, "S1", "--why", "not needed")
	escRun(t, "story", "dissolve", escEpic, "S2", "--why", "not needed")
	escRun(t, "criteria", "add", escEpic, "--text", "$ true # fix"+rtlOverride+"gpj")

	argv := []string{"epic", "close", escEpic}
	got := escRun(t, argv...)
	escWants(t, argv, got, `criterion 1: PASS`, `fix\u{202E}gpj`, `epic:`+escEpic+` -> CLOSED`)
	escNoRaw(t, argv, got)

	stored, err := os.ReadFile(filepath.Join(inst, "dump.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stored), "fix"+rtlOverride+"gpj") {
		t.Fatal("the stored evidence must carry the rune verbatim: the sink renders, it does not normalize")
	}
}

// TestRegressionBidiTitleThroughAnOrdinaryDoor (TC-REG-44, task #183) is the
// half that makes #183 a defect at all: the title is planted through an
// ORDINARY door at exit 0 — one visible rune makes the whole value text, so
// `blankText` admits it and R17 has nothing to say about it — and it is
// lawful forever. It must therefore render escaped at `list`, at `show` and
// in the tracked STATE.md, with the stored dump value verbatim.
func TestRegressionBidiTitleThroughAnOrdinaryDoor(t *testing.T) {
	inst := escTracker(t)
	title := "fix" + rtlOverride + "gpj.exe"
	escRun(t, "create", "--title", title)

	for _, argv := range [][]string{{"list"}, {"show", "#1"}} {
		got := escRun(t, argv...)
		escWants(t, argv, got, `fix\u{202E}gpj.exe`)
		escNoRaw(t, argv, got)
	}
	state, err := os.ReadFile(".selftracked/STATE.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(state), `fix\u{202E}gpj.exe`) {
		t.Fatalf("the projection does not escape the created title:\n%s", state)
	}
	if strings.Contains(string(state), title) {
		t.Fatal("the projection still carries the bidi override raw")
	}
	stored, err := os.ReadFile(filepath.Join(inst, "dump.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stored), title) {
		t.Fatal("the dump must carry the stored title verbatim")
	}
}

// TestRegressionControlBytesThroughACraftedDump (TC-REG-45, task #198) is
// the other planting route: `validateText` refuses C0 and DEL at every write
// door, so a crafted dump loaded by the plain `load` door is the only way to
// reach the state — exactly as R17's own fixtures do it
// (internal/verify/r17_test.go's `loadCrafted` and `craft`). The negative
// control is that the crafted dump still LOADS at exit 0; R17's placement,
// message and severity are unchanged and are pinned by that package's own
// rows, which stay green untouched.
func TestRegressionControlBytesThroughACraftedDump(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	inst := filepath.Join(dir, escInstanceDir)
	if err := os.MkdirAll(inst, 0o750); err != nil {
		t.Fatal(err)
	}
	db, err := schema.Open(filepath.Join(inst, escDatabase))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	const anchor = "zz-anchor-note"
	if _, err := db.ExecContext(t.Context(),
		`INSERT INTO tasks (id, title, status, status_note, created_at, updated_at) VALUES `+
			`(1, 'a lawful title', 'OPEN', '`+anchor+`', '2026-01-02T00:00:00Z', '2026-01-02T00:00:00Z')`,
	); err != nil {
		t.Fatal(err)
	}
	text, err := dump.Serialize(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), anchor) {
		t.Fatalf("the fixture anchor %q is not in the serialized dump", anchor)
	}
	hostile := "esc" + escControl + " del" + delControl + " end"
	crafted := restampedDump(strings.ReplaceAll(string(text), anchor, hostile))

	parsed, err := load.Parse([]byte(crafted))
	if err != nil {
		t.Fatalf("the crafted dump must PARSE: %v", err)
	}
	built, err := load.Build(context.Background(), inst, parsed)
	if err != nil {
		t.Fatalf("the crafted dump must LOAD (plain load, no --force): %v", err)
	}
	if err := os.Rename(built, filepath.Join(inst, escDatabase)); err != nil {
		t.Fatal(err)
	}
	escRegen(t, inst)

	argv := []string{"show", "#1"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `note: esc\u{1B} del\u{7F} end`)
	escNoRaw(t, argv, got)

	var task struct {
		Note string `json:"note"`
	}
	if err := json.Unmarshal([]byte(escRun(t, "show", "#1", "--json")), &task); err != nil {
		t.Fatal(err)
	}
	if task.Note != hostile {
		t.Errorf("show --json must carry the stored bytes unaltered: %+q", task.Note)
	}
}

// TestStaleEscapesTheNameItPrints: link admits a bidi override in a relpath,
// and stale reads git's list unquoted, so the escape is the only thing between
// that name and the terminal. `--json` carries the name unaltered.
func TestStaleEscapesTheNameItPrints(t *testing.T) {
	inst := escTracker(t)
	repo := filepath.Dir(inst)
	name := "zz" + rtlOverride + "-art.md"
	file := filepath.Join(repo, "docs", name)
	git := func(args ...string) {
		t.Helper()
		base := []string{"-C", repo, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "-c", "commit.gpgsign=false"}
		if out, err := exec.Command("git", append(base, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	escRun(t, "paths", "set", escClass, "docs")
	escRun(t, "create", "--title", "a lawful title", "--status", "OPEN")
	escRun(t, "link", "1", escClass+":"+name, "--role", "evidence")
	git("add", "docs")
	git("commit", "-q", "-m", "base")
	if err := os.WriteFile(file, []byte("b"), 0o600); err != nil {
		t.Fatal(err)
	}

	argv := []string{"stale"}
	got := escRun(t, argv...)
	escWants(t, argv, got, `docs/zz\u{202E}-art.md`)
	escNoRaw(t, argv, got)

	var doc struct {
		Stale []string `json:"stale"`
	}
	if err := json.Unmarshal([]byte(escRun(t, "stale", "--json")), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Stale) != 1 || doc.Stale[0] != "docs/"+name {
		t.Errorf("stale --json must carry the name unaltered: %+q", doc.Stale)
	}
}

// restampedDump rewrites a crafted dump's header body_sha256 over the body
// that follows it. From schema v2 the digest is the load door's outermost
// check (§8.5 step 1), so a fixture assembled by text surgery has to stamp
// it the way the serializer would — otherwise every crafted dump is refused
// at the digest and no test below reaches the door it is about.
func restampedDump(text string) string {
	header, body, found := strings.Cut(text, "\n")
	if !found {
		return text
	}
	fields := strings.Fields(header)
	for i, f := range fields {
		if strings.HasPrefix(f, dump.BodyDigestField+"=") {
			fields[i] = dump.BodyDigestField + "=" + dump.BodyDigest(body)
		}
	}

	return strings.Join(fields, " ") + "\n" + body
}
