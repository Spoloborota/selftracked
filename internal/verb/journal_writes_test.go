package verb_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/catalog"
	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/skipmarker"
	"github.com/Spoloborota/selftracked/internal/telemetry"
	"github.com/Spoloborota/selftracked/internal/verb"
)

// §6.1's write markers and typed touched ids, held against EVERY write sub
// the shipped catalog registers rather than a hand-picked few: the walk reads
// the catalog's own write markers, so a write sub added tomorrow fails here
// until it joins writeSubArgv, and each run is judged against what the
// scratch tracker's files and rows show — never against an expected value a
// person wrote down.

// writeSubCase is one write sub's minimal lawful invocation in a scratch
// tracker, or the reason it cannot have one.
type writeSubCase struct {
	// argv is the invocation under test.
	argv []string
	// setup runs first, in order, to bring the scratch tracker to the state
	// argv needs; its invocations are not under test.
	setup [][]string
	// bare runs in an empty directory instead of a scratch tracker.
	bare bool
	// exempt, when set, is why the sub cannot run in a scratch tracker; the
	// walk names it and runs nothing.
	exempt string
}

// scratchCorpus is the corpus `import` reads in every scratch tracker.
const scratchCorpus = "corpus.json"

// scratchCorpusBody is one path-dictionary row, so an import lands a typed
// row and the corpus fingerprint §6.1 never lists.
const scratchCorpusBody = `{"paths":[{"class":"zzimp","scope":"","root":"work/imp"}]}`

// cmd spells one invocation. The words travel as call arguments, so the
// table never restates as literals the verb names the package's own
// registrations spell.
func cmd(words ...string) []string { return words }

// sub is one table entry: argv under test, after the setup invocations.
func sub(argv []string, setup ...[]string) writeSubCase {
	return writeSubCase{argv: argv, setup: setup}
}

// writeSubArgv is the table every write sub of the shipped catalog must be
// in. An entry carries no key of its own: the sub it covers is read off its
// argv by the registry (subKey), so the table cannot name a sub its argv
// does not run.
func writeSubArgv() []writeSubCase {
	task := cmd("create", "--title", "one", "--status", "OPEN")
	task2 := cmd("create", "--title", "two", "--status", "OPEN")
	epic := cmd("epic", "create", escEpic, "--goal", "a lawful goal")
	activate := cmd("epic", "activate", escEpic)
	story := cmd("story", "add", escEpic, "--title", "the story")
	story2 := cmd("story", "add", escEpic, "--title", "the second story")
	ready := cmd("story", "ready", escEpic, "S1")
	start := cmd("story", "start", escEpic, "S1")
	block := cmd("story", "block", escEpic, "S1", "--reason", "which wording?")
	dissolve1 := cmd("story", "dissolve", escEpic, "S1", "--why", "not needed")
	dissolve2 := cmd("story", "dissolve", escEpic, "S2", "--why", "not needed")
	runnable := cmd("criteria", "add", escEpic, "--text", "$ true")
	closeEpic := cmd("epic", "close", escEpic)
	paths := cmd("paths", "set", escClass, "work/zz")
	artifact := escClass + ":note.md"
	link := cmd("link", "1", artifact, "--role", "evidence")

	return []writeSubCase{
		sub(cmd("create", "--title", "one")),
		sub(cmd("set-status", "1", "OPEN"), cmd("create", "--title", "one")),
		sub(cmd("reopen", "1", "--why", "the fix did not hold"),
			task, cmd("set-status", "1", "DONE", "--note", "shipped")),
		sub(cmd("park", "1", "--why", "waiting on the owner"), task),
		sub(cmd("unpark", "1"), task, cmd("park", "1", "--why", "waiting on the owner")),
		sub(cmd("edit", "1", "--title", "two"), task),
		sub(epic),
		sub(activate, epic),
		sub(cmd("epic", "pause", escEpic, "--why", "waiting on the owner"), epic, activate),
		sub(cmd("epic", "dissolve", escEpic, "--why", "not needed"), epic),
		sub(closeEpic, epic, activate, story, story2, dissolve1, dissolve2, runnable),
		sub(cmd("rel", "add", "2", "relates", "1"), task, task2),
		sub(cmd("rel", "rm", "2", "relates", "1"), task, task2, cmd("rel", "add", "2", "relates", "1")),
		sub(link, paths, task),
		sub(cmd("unlink", "1", artifact), paths, task, link),
		sub(runnable, epic, activate),
		sub(cmd("criteria", "met", escEpic, "1", "--evidence", "signed in the review"),
			epic, activate, cmd("criteria", "add", escEpic, "--text", "the owner signs the review")),
		sub(cmd("criteria", "check", escEpic), epic, activate, runnable),
		sub(cmd("criteria", "edit", escEpic, "1", "--text", "$ true # edited"), epic, activate, runnable),
		sub(cmd("state")),
		sub(paths),
		sub(cmd("paths", "move", escClass, "work/yy"), paths),
		sub(cmd("config", "set", "idle_days", "7")),
		sub(story, epic, activate),
		sub(ready, epic, activate, story),
		sub(start, epic, activate, story, ready),
		sub(block, epic, activate, story),
		sub(cmd("story", "unblock", escEpic, "S1", "--resolution", "the shorter wording"),
			epic, activate, story, block),
		sub(cmd("story", "done", escEpic, "S1", "--commits", "a1b2c3d", "--gate", "go test ./..."),
			epic, activate, story, ready, start),
		sub(dissolve1, epic, activate, story),
		sub(cmd("worklog", "add", escEpic, "--story", "V-1", "--state", "DONE", "--note", "validated"),
			epic, activate, story, story2, dissolve1, dissolve2, runnable, closeEpic),
		sub(cmd("import", "--file", scratchCorpus)),
		sub(cmd("dump")),
		// On a current tracker: nothing to migrate, so nothing written.
		sub(cmd("migrate")),
		// With a skip marker pending, so the rebuild also commits the one
		// row §6.1 lets `load` commit, and that row's entity is the marker.
		sub(cmd("load", "--force"), cmd("gate", "skip-mark")),
		{argv: cmd("init"), bare: true},
	}
}

// shippedRegistry registers the catalog cmd/strk installs.
func shippedRegistry(t *testing.T) *cli.Registry {
	t.Helper()

	reg := &cli.Registry{}
	for _, v := range catalog.Verbs() {
		if err := reg.Register(v); err != nil {
			t.Fatalf("register %q: %v", v.Name, err)
		}
	}

	return reg
}

// subKey reads which sub argv invokes off the registry, the way the
// dispatcher reads it: the verb, then the subverb when the verb declares
// named forms. The key is "verb sub", or "verb" alone for a verb without
// subverbs; "" when argv invokes no registered sub.
func subKey(reg *cli.Registry, argv []string) string {
	if len(argv) == 0 {
		return ""
	}
	for _, v := range reg.Verbs() {
		if v.Name != argv[0] {
			continue
		}
		for i := range v.Subs {
			switch name := v.Subs[i].Name; {
			case name == "":
				return v.Name
			case len(argv) > 1 && name == argv[1]:
				return v.Name + " " + name
			}
		}
	}

	return ""
}

// writeSubs names every sub of the shipped catalog whose write marker is
// cli.WritesYes, in the registry's order, keyed as subKey keys them.
func writeSubs(reg *cli.Registry) []string {
	var keys []string
	for _, v := range reg.Verbs() {
		for i := range v.Subs {
			if v.Subs[i].Help.Writes == cli.WritesYes {
				keys = append(keys, strings.TrimSpace(v.Name+" "+v.Subs[i].Name))
			}
		}
	}

	return keys
}

// TestEveryWriteSubJournalsWhatItDid walks every write sub of the shipped
// catalog through one journalled run in its own scratch tracker and holds
// the record to ground truth read independently of the journal: `wrote_row`
// to whether the database's rows changed, `wrote_file` to whether the
// database file was replaced or the dump or STATE.md regenerated, and
// `touched` to the events rows the run added — each one listed with the
// type touchedOf gives it, unless it is one of §6.1's two exclusions. A write
// sub with no writeSubArgv entry fails the walk by name.
func TestEveryWriteSubJournalsWhatItDid(t *testing.T) {
	t.Setenv("DO_NOT_TRACK", "")
	t.Setenv("STRK_NO_JOURNAL", "")

	reg := shippedRegistry(t)
	subs := writeSubs(reg)
	table := map[string]writeSubCase{}
	for _, tc := range writeSubArgv() {
		key := subKey(reg, tc.argv)
		_, dup := table[key]
		switch {
		case !slices.Contains(subs, key):
			t.Errorf("writeSubArgv entry %v invokes no write sub of the shipped catalog", tc.argv)
		case dup:
			t.Errorf("writeSubArgv holds a second entry for %q: %v", key, tc.argv)
		default:
			table[key] = tc
		}
	}
	for _, key := range subs {
		tc, ok := table[key]
		switch {
		case !ok:
			t.Errorf("write sub %q has no writeSubArgv entry: give it a minimal invocation, "+
				"or an exemption naming why it cannot run in a scratch tracker", key)
		case tc.exempt != "":
			t.Logf("%s is exempt: %s", key, tc.exempt)
		default:
			t.Run(key, func(t *testing.T) { checkWriteSub(t, tc) })
		}
	}
}

// checkWriteSub runs one table entry and asserts its record against the
// scratch tracker's state before and after it.
func checkWriteSub(t *testing.T, tc writeSubCase) {
	t.Helper()

	if tc.bare {
		t.Chdir(t.TempDir())
	} else {
		escTracker(t)
		furnishScratch(t)
	}
	for _, step := range tc.setup {
		escRun(t, step...)
	}
	before := snapTracker(t)
	got := journalledRun(t, tc.argv...)
	after := snapTracker(t)

	// §6.1, the journal record's `wrote_row` member: it is "the invocation
	// committed a tracker row", so its truth is whether what the database
	// holds changed, read as the canonical dump — not the events count
	// alone. The two part in the spec's own cases: `init` commits its seeded
	// rows outside the events-row pipeline
	// (`buildDatabase` in internal/scaffold/scaffold.go), and a `load` rebuild
	// re-lands every row yet commits one only when it converts a pending skip
	// marker.
	wroteRow := !bytes.Equal(before.rows, after.rows)
	// The same sentence: `wrote_file` is "replaced the database file or
	// regenerated the tracked dump or STATE.md".
	wroteFile := before.db.replaced(after.db) || before.dumpFile.rewritten(after.dumpFile) ||
		before.state.rewritten(after.state)
	if *got.WroteRow != wroteRow {
		t.Errorf("%v: wrote_row %v; the database's rows changed: %v", tc.argv, *got.WroteRow, wroteRow)
	}
	if *got.WroteFile != wroteFile {
		t.Errorf("%v: wrote_file %v; a tracked file was replaced or regenerated: %v",
			tc.argv, *got.WroteFile, wroteFile)
	}

	var last int64
	if n := len(before.events); n > 0 {
		last = before.events[n-1].seq
	}
	for _, ev := range after.events {
		if ev.seq > last {
			checkTouched(t, tc.argv, ev, got.Touched)
		}
	}
}

// fingerprintEntity is the corpus fingerprint's events-row entity, `corpus:`
// and 64 lowercase hex digits (§6.2, R8).
var fingerprintEntity = regexp.MustCompile(`^corpus:[0-9a-f]{64}$`)

// checkTouched holds one added events row to the record's `touched`: the
// pending skip marker and a corpus fingerprint are never listed (§6.1);
// every other entity is listed, typed as touchedOf types it — and one it
// cannot type is a producer §6.1's closed set has no answer for.
func checkTouched(t *testing.T, argv []string, ev eventRow, touched []telemetry.TouchedID) {
	t.Helper()

	if ev.entity == skipmarker.Entity || fingerprintEntity.MatchString(ev.entity) {
		for _, id := range touched {
			if id.ID == ev.entity {
				t.Errorf("%v: the %s row's entity is listed as touched %+v; §6.1 never lists it", argv, ev.event, id)
			}
		}

		return
	}
	want, ok := verb.TouchedOf(ev.entity, ev.event)
	if !ok {
		t.Errorf("%v: the %s row's entity %q has no type in §6.1's closed set "+
			"and is neither the skip marker nor a corpus fingerprint", argv, ev.event, ev.entity)

		return
	}
	if !slices.Contains(touched, want) {
		t.Errorf("%v: the %s row's entity %q is missing from touched %+v; want %+v",
			argv, ev.event, ev.entity, touched, want)
	}
}

// furnishScratch lays down the files the table's invocations read: the
// artifact `link` resolves under the root `paths set` registers, and the
// corpus `import` backfills.
func furnishScratch(t *testing.T) {
	t.Helper()

	for _, dir := range []string{filepath.Join("work", "zz"), filepath.Join("work", "imp")} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join("work", "zz", "note.md"), []byte("note\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(scratchCorpus, []byte(scratchCorpusBody), 0o600); err != nil {
		t.Fatal(err)
	}
}

// fileSnap is one path's identity and bytes; the zero value is an absent
// path.
type fileSnap struct {
	info os.FileInfo
	sum  [sha256.Size]byte
}

func snapFile(t *testing.T, path string) fileSnap {
	t.Helper()

	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fileSnap{}
	}
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return fileSnap{info: info, sum: sha256.Sum256(b)}
}

// replaced reports that the path names another file than it did: created,
// removed, or renamed over — how a rebuild lands the database. A row
// committed in place changes the database's bytes and is not this.
func (s fileSnap) replaced(later fileSnap) bool {
	if (s.info == nil) != (later.info == nil) {
		return true
	}

	return s.info != nil && !os.SameFile(s.info, later.info)
}

// rewritten reports replaced, or written in place: a new modification time
// or new bytes — either way a derived file can be regenerated.
func (s fileSnap) rewritten(later fileSnap) bool {
	if s.replaced(later) {
		return true
	}

	return s.info != nil && (!s.info.ModTime().Equal(later.info.ModTime()) || s.sum != later.sum)
}

// eventRow is one events row as the ground truth reads it.
type eventRow struct {
	seq    int64
	entity string
	event  string
}

// trackerSnap is everything the ground truth reads, taken before and after
// one invocation.
type trackerSnap struct {
	// rows is the canonical dump of what the database holds; nil with no
	// database.
	rows []byte
	// events is the events table in seq order.
	events []eventRow
	// db, dumpFile and state are the three tracked-or-replaced files §6.1's
	// `wrote_file` names.
	db, dumpFile, state fileSnap
}

func snapTracker(t *testing.T) trackerSnap {
	t.Helper()

	path := filepath.Join(escInstanceDir, escDatabase)
	s := trackerSnap{
		db:       snapFile(t, path),
		dumpFile: snapFile(t, filepath.Join(escInstanceDir, "dump.sql")),
		state:    snapFile(t, filepath.Join(escInstanceDir, "STATE.md")),
	}
	if s.db.info == nil {
		return s
	}
	db, err := schema.OpenRead(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if s.rows, err = dump.Serialize(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	cur, err := db.QueryContext(t.Context(), `SELECT seq, entity, event FROM events ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cur.Close() }()
	for cur.Next() {
		var r eventRow
		if err := cur.Scan(&r.seq, &r.entity, &r.event); err != nil {
			t.Fatal(err)
		}
		s.events = append(s.events, r)
	}
	if err := cur.Err(); err != nil {
		t.Fatal(err)
	}

	return s
}
