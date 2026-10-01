package verb

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
)

// The two tokens this file asserts on by name, spelled once: the
// configuration key it mutates and the event that mutation writes.
const (
	configEvent = "config"
	idleDaysKey = "idle_days"
)

// TC-REG-12 (#106): three event writers stored a DERIVED token in
// `events.entity` where §5.9 and R8 name the canonical one.
//
//   - `link archive`/`unarchive` built the entity from the caller's raw
//     reference while the artifacts row stores the cleaned relpath.
//     Archive and unarchive are not in R8's carve-out, so `run:./out.txt`
//     appended a row R8 can never resolve — append-only, uncreatable by
//     any healing verb, and `verify` red from then on.
//   - `config` and `paths` ARE carved out, and the carve-out's own reason
//     is that their entity is the affected token verbatim; appending the
//     value made two mutations of one key, or of one dictionary row, two
//     different entities, so no lookup by the row's own token found its
//     history.
//
// The three writers are driven through their verbs against a real
// instance, because the entity each one records is a property of the verb
// and not of a token-building helper.
func TestEventEntitiesCarryTheCanonicalToken(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	env := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}

	// An ephemeral class keeps the artifact half about the token and not
	// about a file on disk (§6.2's existence rule is class-scoped).
	if err := pathsSet(env, []string{"run", "runs"}, true, ""); err != nil {
		t.Fatalf("paths set: %v", err)
	}
	if err := pathsSet(env, []string{"doc@ext", "vendor/doc"}, true, ""); err != nil {
		t.Fatalf("paths set (scoped): %v", err)
	}
	if err := pathsMove(env, []string{"doc@ext", "vendor/doc2"}, false); err != nil {
		t.Fatalf("paths move: %v", err)
	}
	if err := configSet(env, []string{idleDaysKey, "7"}); err != nil {
		t.Fatalf("config set: %v", err)
	}
	if err := epicCreate(env, "e", "g"); err != nil {
		t.Fatalf("epic create: %v", err)
	}
	// The link is spelled canonically and the archive is not: the two
	// spellings resolve to ONE artifacts row, which is exactly how the
	// unresolvable entity used to be born.
	if err := linkArtifact(env, "epic:e", "run:out/log.txt", "evidence", ""); err != nil {
		t.Fatalf("link: %v", err)
	}
	if err := archiveArtifact(env, "run:./out/log.txt", true, false); err != nil {
		t.Fatalf("link archive: %v", err)
	}
	if err := archiveArtifact(env, "run:out/./log.txt", false, false); err != nil {
		t.Fatalf("link unarchive: %v", err)
	}

	want := map[string][]string{
		evPaths:     {"run", "doc@ext", "doc@ext"},
		configEvent: {idleDaysKey},
		evArchive:   {"run:out/log.txt"},
		evUnarchive: {"run:out/log.txt"},
	}
	got := eventEntities(t)
	for event, wantEntities := range want {
		gotEntities := got[event]
		if len(gotEntities) != len(wantEntities) {
			t.Errorf("%s events are %v, want %v", event, gotEntities, wantEntities)
			continue
		}
		for i := range wantEntities {
			if gotEntities[i] != wantEntities[i] {
				t.Errorf("%s event %d entity is %q, want %q", event, i, gotEntities[i], wantEntities[i])
			}
		}
	}

	// R8 is the rule the artifact half broke, and a lookup by the row's
	// own token is what the exempt half broke; both are asserted, because
	// a canonical string that no rule and no reader can use would be a
	// cosmetic fix.
	assertR8Green(t)
	assertHistoryByToken(t, idleDaysKey, configEvent, 1)
	assertHistoryByToken(t, "doc@ext", evPaths, 2)
}

// eventEntities reads the instance's trail as event → entities, in seq
// order, from a read-only connection opened after the verbs have run.
func eventEntities(t *testing.T) map[string][]string {
	t.Helper()

	db := openInstanceRead(t)
	rows, err := db.QueryContext(t.Context(), `SELECT event, entity FROM events ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	out := make(map[string][]string)
	for rows.Next() {
		var event, entity string
		if err := rows.Scan(&event, &entity); err != nil {
			t.Fatal(err)
		}
		out[event] = append(out[event], entity)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return out
}

// assertR8Green runs the rule the archive entity used to break. R8 is read
// out of the whole DB-only set rather than called directly, so the test
// asks the same code `verify` and `load` ask.
func assertR8Green(t *testing.T) {
	t.Helper()

	violations, err := rules.DBOnly(t.Context(), openInstanceRead(t))
	if err != nil {
		t.Fatalf("rules: %v", err)
	}
	for _, v := range violations {
		if v.Rule == "R8" {
			t.Errorf("R8 violation: %s", v.Message)
		}
	}
}

// assertHistoryByToken is the exempt half's own test: the point of an
// entity that carries the affected token verbatim is that the token
// retrieves the row's history, which `key=value` and `class:root` did not.
func assertHistoryByToken(t *testing.T, token, event string, want int) {
	t.Helper()

	var n int
	if err := openInstanceRead(t).QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM events WHERE entity = ? AND event = ?`, token, event).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != want {
		t.Errorf("a lookup by %q found %d %s row(s), want %d", token, n, event, want)
	}
}

func openInstanceRead(t *testing.T) *sql.DB {
	t.Helper()

	db, err := schema.OpenRead(filepath.Join(instanceDir, dbFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return db
}
