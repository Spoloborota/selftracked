package verify_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/rules"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// R17's fixtures are built the only way its state is reachable (§7): a
// crafted dump LOADED into a scratch tracker — plain `load`, no `--force` —
// and then verified. A fixture that reached the state by raw SQL would test
// the rule against a state the rule's own message says arrives another way.
//
// Every hostile byte is constructed here from an ESCAPED Go literal. No
// tracked file in this repository stores a raw control character, so `cat`,
// `diff` and a CI log cannot re-emit into a terminal the bytes the rule
// exists to keep out of one.

// The lawful seed each fixture starts from. Distinctive tokens, so a textual
// mutation below names exactly one column family.
var r17Seed = []string{
	`INSERT INTO path_dictionary (class, scope, root) VALUES ('zzclass', 'zzscope', 'docs/zz')`,
	`INSERT INTO epics (slug, goal, status, created_at) ` +
		`VALUES ('zz-epic', 'a lawful goal', 'ACTIVE', '2026-01-01T00:00:00Z')`,
	`INSERT INTO stories (epic, id, title) VALUES ('zz-epic', 'S1', 'a lawful title')`,
	`INSERT INTO artifacts (class, scope, relpath) VALUES ('zzclass', 'zzscope', 'docs/zz/a.md')`,
}

// loadCrafted rebuilds the harness's database from text through §8.5's own
// door — load.Build is the function the `load` verb calls, and the rename is
// `land`'s. It returns the loader's verdict so a caller can assert the dump
// was ACCEPTED: R17's whole subject is state that passes this door.
func (h *harness) loadCrafted(text []byte) error {
	h.t.Helper()
	parsed, err := load.Parse(text)
	if err != nil {
		return err
	}
	built, err := load.Build(context.Background(), h.dir, parsed)
	if err != nil {
		return err
	}
	if err := os.Rename(built, filepath.Join(h.dir, "db.sqlite")); err != nil {
		h.t.Fatal(err)
	}
	// The derived pair is regenerated from what landed, so R1 stays green and
	// R17 is the only rule with anything to say.
	h.regen()
	return nil
}

// r17SweepSeed is r17Seed's epic CLOSED and carrying a lawful day-only
// close_sweep. The column's shape clause (amendment
// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store) cannot be
// fixtured off r17Seed: §5.3's cross-field CHECK makes close_sweep empty on
// every non-CLOSED epic, so a non-empty value has nowhere to sit until the epic
// is CLOSED. `2026-01-05` is the anchor those fixtures mutate. The epic's close
// events row is seeded with it: R12 IS in rules.DBOnly, so a CLOSED epic with no
// events trail makes §8.5's door refuse the crafted dump, and the fixture would
// then be testing the loader instead of the rule.
var r17SweepSeed = []string{
	r17Seed[0],
	`INSERT INTO epics (slug, goal, status, close_sweep, created_at) ` +
		`VALUES ('zz-epic', 'a lawful goal', 'CLOSED', '2026-01-05', '2026-01-01T00:00:00Z')`,
	`INSERT INTO events (at, entity, event, detail) ` +
		`VALUES ('2026-01-01T00:00:00Z', 'epic:zz-epic', 'epic', 'close: a lawful sweep')`,
	r17Seed[2],
	r17Seed[3],
}

// r17StampSeed is r17Seed plus one lawful row in each remaining table that
// holds §5's stored timestamp form — the four columns the amendment
// the-timestamp-form-is-judged-in-every-column-that-holds-it binds. r17Seed
// carries no tasks, worklog or events row at all, so the columns have nowhere
// to sit until they are seeded here.
//
// Every stamp is DISTINCT, and that is the fixture's load-bearing property:
// craftSeed replaces a literal in the dump TEXT, so a value shared with another
// column would seat the defect in several rows at once and the per-column
// assertion below would prove nothing. The rows are lawful in every other
// rule's eyes so R17 is the only rule with anything to say: the worklog row
// names a real story of its epic at a contiguous seq (R4), the events row's
// entity resolves to the seeded task (R8), and the task is OPEN so R12's
// terminal-trail clause does not apply.
var r17StampSeed = []string{
	r17Seed[0],
	r17Seed[1],
	r17Seed[2],
	r17Seed[3],
	`INSERT INTO tasks (title, status, created_at, updated_at) ` +
		`VALUES ('a lawful task', 'OPEN', '2026-03-02T00:00:00Z', '2026-03-03T00:00:00Z')`,
	`INSERT INTO worklog (epic, seq, story, date, state) ` +
		`VALUES ('zz-epic', 1, 'S1', '2026-03-04T00:00:00Z', 'IN-PROGRESS')`,
	`INSERT INTO events (at, entity, event, detail) ` +
		`VALUES ('2026-03-06T00:00:00Z', '#1', 'create', 'a lawful task')`,
}

// r17StampColumn is one of those four columns: the anchor r17StampSeed gives it
// and the prefix R17's own label renders for the row it sits in.
type r17StampColumn struct {
	anchor string // the quoted SQL literal craftSeed mutates
	where  string // the finding's leading "<row>: <column>"
}

var r17StampColumns = map[string]r17StampColumn{
	"tasks.created_at": {anchor: `'2026-03-02T00:00:00Z'`, where: `task #1: created_at`},
	"tasks.updated_at": {anchor: `'2026-03-03T00:00:00Z'`, where: `task #1: updated_at`},
	"worklog.date":     {anchor: `'2026-03-04T00:00:00Z'`, where: `worklog "zz-epic"/1: date`},
	"events.at":        {anchor: `'2026-03-06T00:00:00Z'`, where: `events seq 1: at`},
}

// r17StampLegs are the malformed shapes TC-OBS-129 enumerates for
// epics.created_at, derived from whichever anchor is under test so each column
// is judged against the same five legs. The fractional-second leg is the one
// that discriminates the implementation: Go's seconds element accepts a
// fractional part the layout does not carry, so time.Parse alone admits it and
// only the parse-AND-reformat round trip rejects it.
var r17StampLegs = map[string]func(anchor string) string{
	"in no timestamp form at all": func(string) string { return `'zzzz'` },
	"with a fractional second": func(a string) string {
		return strings.Replace(a, `Z'`, `.5Z'`, 1)
	},
	"carrying a numeric offset": func(a string) string {
		return strings.Replace(a, `Z'`, `+02:00'`, 1)
	},
	"spelled in lowercase": strings.ToLower,
	"day-only":             func(a string) string { return a[:11] + `'` },
}

// craft seeds a lawful tracker, serializes it, replaces one literal in the
// dump text, and loads the result back. `old` must be present, so a fixture
// whose anchor drifts fails loudly instead of testing nothing.
func craft(t *testing.T, old, replacement string) *harness {
	t.Helper()
	return craftSeed(t, r17Seed, old, replacement)
}

// craftSeed is craft over a caller-chosen seed, for a clause whose column
// cannot hold its subject in the default one.
func craftSeed(t *testing.T, seed []string, old, replacement string) *harness {
	t.Helper()
	h := newHarness(t)
	craftInto(h, seed, old, replacement)
	return h
}

// craftInto is craftSeed's body over a harness the caller already owns, for
// a fixture whose loop hands it one. The two paths stay one function, so a
// fixture cannot reach R17's state by a second, weaker route. BOTH guards
// travel with it: an absent anchor means the mutation hit nothing, and a
// dump the loader refuses means the fixture never reached the state under
// test — each is a fatal defect in the fixture, never a silent green.
func craftInto(h *harness, seed []string, old, replacement string) {
	h.t.Helper()
	for _, stmt := range seed {
		h.exec(stmt)
	}
	var text []byte
	h.withDB(func(db *sql.DB) {
		var err error
		text, err = dump.Serialize(context.Background(), db)
		if err != nil {
			h.t.Fatal(err)
		}
	})
	if !strings.Contains(string(text), old) {
		h.t.Fatalf("the fixture anchor %q is not in the serialized dump", old)
	}
	crafted := restampedDump(strings.ReplaceAll(string(text), old, replacement))
	if err := h.loadCrafted([]byte(crafted)); err != nil {
		h.t.Fatalf("the crafted dump must LOAD (plain load, no --force): %v", err)
	}
}

// r17Findings is every R17 message in a report, in order.
func r17Findings(vs []rules.Violation) []string {
	var out []string
	for _, v := range vs {
		if v.Rule == "R17" {
			out = append(out, v.Message)
		}
	}
	return out
}

func requireR17(t *testing.T, h *harness, want string) []string {
	t.Helper()
	got := r17Findings(h.verify(false).Red)
	for _, m := range got {
		if strings.Contains(m, want) {
			return got
		}
	}
	t.Fatalf("no red R17 finding containing %q; got %v", want, got)
	return nil
}

// TestR17RedOnePerClause is §7's fixture obligation: one row per clause of
// the rule, each asserted by rule name AND by message content, each reached
// by loading a crafted dump.
func TestR17RedOnePerClause(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ old, replacement, want string }{
		"a control byte in a goal": {
			old: `'a lawful goal'`, replacement: "'a lawful\x01goal'",
			want: `epic "zz-epic": goal holds a control character (0x01) at rune 8`,
		},
		// The case a SQL predicate cannot see, and therefore the one that
		// proves the verdict is computed in Go.
		"a NUL-prefixed goal": {
			old: `'a lawful goal'`, replacement: "'\x00a lawful goal'",
			want: `epic "zz-epic": goal holds a control character (0x00) at rune 0`,
		},
		// Validity, the clause the amendment
		// `invalid-utf8-is-refused-at-every-text-door` added. After that
		// amendment a crafted dump is the ONLY way to reach this state: no
		// door will produce it, which is R17's whole subject.
		"an invalid sequence in a goal": {
			old: `'a lawful goal'`, replacement: "'a lawful\xffgoal'",
			want: `epic "zz-epic": goal is not valid UTF-8 (first invalid byte at offset 8)`,
		},
		"a control byte in a story title": {
			old: `'a lawful title'`, replacement: "'a lawful\x7ftitle'",
			want: `story "zz-epic"/"S1": title holds a control character (0x7f)`,
		},
		"a non-kebab slug": {
			old: `'zz-epic'`, replacement: `'Not_Kebab'`,
			want: `slug "Not_Kebab" is not §4's kebab grammar`,
		},
		"an over-bound slug": {
			old: `'zz-epic'`, replacement: `'` + strings.Repeat("z", textrules.SlugMax+1) + `'`,
			want: `is 65 runes, past §4's 64-rune bound`,
		},
		// `S1x` is the shape ddl.sql's `CHECK (id GLOB 'S[0-9]*')` admits.
		"a story id the schema GLOB admits": {
			old: `'S1'`, replacement: `'S1x'`,
			want: "id \"S1x\" is not `S` followed by a decimal number inside §4's int64 ceiling",
		},
		"a story id past the int64 ceiling": {
			old: `'S1'`, replacement: `'S9223372036854775808'`,
			want: "id \"S9223372036854775808\" is not `S` followed by a decimal number",
		},
		"an over-bound artifact class": {
			old: `'zzclass'`, replacement: `'` + strings.Repeat("c", textrules.ClassMax+1) + `'`,
			want: `class "` + strings.Repeat("c", textrules.ClassMax) + textrules.ClipMark +
				`" is 65 runes, past §4's 64-rune bound on a class`,
		},
		"an over-bound scope": {
			old: `'zzscope'`, replacement: `'` + strings.Repeat("s", textrules.ScopeMax+1) + `'`,
			want: `is 65 runes, past §4's 64-rune bound on a scope`,
		},
		"an over-bound relpath": {
			old: `'docs/zz/a.md'`, replacement: `'` + strings.Repeat("r", textrules.RelpathMax+1) + `'`,
			want: `is 513 runes, past §4's 512-rune bound on a relpath`,
		},
		// The date-shape clause the amendment
		// `epics-created-at-is-bounded-and-shaped` added. `epics.created_at`
		// is R10 trigger (b)'s anchor, and no verb can write a value outside
		// §5's one stored timestamp form, so a value in any other form
		// arrived through `load` or raw SQL — R17's whole subject.
		"a created_at in no timestamp form at all": {
			old: `'2026-01-01T00:00:00Z'`, replacement: `'zzzz'`,
			want: "created_at \"zzzz\" is not §5's stored timestamp form `2006-01-02T15:04:05Z`",
		},
		// The leak `time.Parse` alone admits: Go's seconds element accepts a
		// fractional part the layout does not carry, so only the reformat
		// round trip rejects this.
		"a created_at with a fractional second": {
			old: `'2026-01-01T00:00:00Z'`, replacement: `'2026-01-01T00:00:00.5Z'`,
			want: `created_at "2026-01-01T00:00:00.5Z" is not §5's stored timestamp form`,
		},
		"a created_at carrying a numeric offset": {
			old: `'2026-01-01T00:00:00Z'`, replacement: `'2026-01-01T00:00:00+02:00'`,
			want: `created_at "2026-01-01T00:00:00+02:00" is not §5's stored timestamp form`,
		},
		"a created_at spelled in lowercase": {
			old: `'2026-01-01T00:00:00Z'`, replacement: `'2026-01-01t00:00:00z'`,
			want: `created_at "2026-01-01t00:00:00z" is not §5's stored timestamp form`,
		},
		"a day-only created_at": {
			old: `'2026-01-01T00:00:00Z'`, replacement: `'2026-01-01'`,
			want: `created_at "2026-01-01" is not §5's stored timestamp form`,
		},
		"an over-bound path root": {
			old: `'docs/zz'`, replacement: `'` + strings.Repeat("p", textrules.PathRootMax+1) + `'`,
			want: `is 513 runes, past §4's 512-rune bound on a root`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := craft(t, tc.old, tc.replacement)
			got := requireR17(t, h, tc.want)
			// R16's convention: every finding says what can and cannot clear
			// it, and R17's subject is state no verb wrote.
			for _, m := range got {
				if !strings.Contains(m, "no verb wrote this value") {
					t.Errorf("a finding without its repair clause: %q", m)
				}
				// Asserted on bytes: a report about an undecodable value must
				// not be undecodable itself.
				if !utf8.ValidString(m) {
					t.Errorf("a finding is not valid UTF-8: %q", m)
				}
			}
		})
	}
}

// r17V3Seed is r17Seed plus lawful rows carrying four of the values R17
// scans: a task's story and a criterion's commits, both columns of schema
// version 3, a story link's note, in the table version 3 added, and a task
// link's note beside it. The commits and note anchors are distinct literals,
// so a mutation of one seats its defect in exactly one row.
var r17V3Seed = []string{
	r17Seed[0],
	r17Seed[1],
	r17Seed[2],
	r17Seed[3],
	`INSERT INTO epic_criteria (epic, seq, criterion, commits) ` +
		`VALUES ('zz-epic', 1, 'a lawful criterion', 'legacy: a lawful why')`,
	`INSERT INTO tasks (title, status, epic, story, created_at, updated_at) ` +
		`VALUES ('a lawful task', 'OPEN', 'zz-epic', 'S1', '2026-03-02T00:00:00Z', '2026-03-03T00:00:00Z')`,
	`INSERT INTO events (at, entity, event, detail) ` +
		`VALUES ('2026-03-06T00:00:00Z', '#1', 'create', 'a lawful task')`,
	`INSERT INTO task_artifacts (task, artifact, role, note) VALUES (1, 1, 'evidence', 'a lawful task link')`,
	`INSERT INTO story_artifacts (epic, story, artifact, role, note) ` +
		`VALUES ('zz-epic', 'S1', 1, 'grounding', 'a lawful story link')`,
}

// TestR17ScansTheVersion3Columns plants a control byte in each of those four
// values and asserts the finding names the row by its table's label, keys and
// all. The story_artifacts leg is the one that pins that label's artifact half.
//
// tasks.story can hold the byte: its only CHECK ties a story to an epic, and
// the (epic, story) foreign key is satisfied because the mutation rewrites
// every `'S1'` literal, the stories row's id included — whose GLOB constrains
// nothing after the first digit.
func TestR17ScansTheVersion3Columns(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ old, replacement, want string }{
		"a control byte in a task's story": {
			old: `'S1'`, replacement: "'S1\x01'",
			want: `task #1: story holds a control character (0x01) at rune 2`,
		},
		"a control byte in a criterion's commits": {
			old: `'legacy: a lawful why'`, replacement: "'legacy: a lawful\x01why'",
			want: `epic "zz-epic" criterion 1: commits holds a control character (0x01) at rune 16`,
		},
		"a control byte in a task link's note": {
			old: `'a lawful task link'`, replacement: "'a lawful\x01task link'",
			want: `task #1 ↔ artifact 1: note holds a control character (0x01) at rune 8`,
		},
		"a control byte in a story link's note": {
			old: `'a lawful story link'`, replacement: "'a lawful\x01story link'",
			want: `story "zz-epic"/"S1" ↔ artifact 1: note holds a control character (0x01) at rune 8`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requireR17(t, craftSeed(t, r17V3Seed, tc.old, tc.replacement), tc.want)
		})
	}

	// The negative control: the lawful seed itself gives R17 nothing to say,
	// so every finding above comes from the planted byte.
	t.Run("the lawful seed is green", func(t *testing.T) {
		t.Parallel()
		h := newHarness(t)
		for _, stmt := range r17V3Seed {
			h.exec(stmt)
		}
		h.regen()
		rep := h.verify(false)
		if got := r17Findings(append(rep.Red, rep.Advisory...)); len(got) != 0 {
			t.Errorf("R17 fired on the lawful version 3 seed: %v", got)
		}
	})
}

// TestR17SeesWhatSQLCannot pins the reason §7 excludes a pure-SQL predicate:
// on this project's driver a stored value prefixed with 0x00 measures as
// EMPTY to SQLite's text functions while the bytes are genuinely stored. The
// SQL half of the assertion is what makes the Go half necessary.
func TestR17SeesWhatSQLCannot(t *testing.T) {
	t.Parallel()
	h := craft(t, `'a lawful goal'`, "'\x00a lawful goal'")
	h.withDB(func(db *sql.DB) {
		var sqlLen int
		if err := db.QueryRowContext(context.Background(),
			`SELECT LENGTH(goal) FROM epics WHERE slug = 'zz-epic'`).Scan(&sqlLen); err != nil {
			t.Fatal(err)
		}
		if sqlLen != 0 {
			t.Fatalf("LENGTH() = %d; the premise of R17's Go-side verdict is that it reads 0", sqlLen)
		}
		var goal string
		if err := db.QueryRowContext(context.Background(),
			`SELECT goal FROM epics WHERE slug = 'zz-epic'`).Scan(&goal); err != nil {
			t.Fatal(err)
		}
		if goal != "\x00a lawful goal" {
			t.Fatalf("the stored bytes are %q; the value must survive the load whole", goal)
		}
	})
	requireR17(t, h, "control character (0x00)")
}

// TestR17OutputIsSafe is asserted on BYTES, not on a human reading of the
// report: the finding emits no raw control byte, and quotes no value past
// §11.1's identifier bound. The oracle counts filler runes independently —
// a test that asked the clip for its own expectation would pass against any
// bound at all.
func TestR17OutputIsSafe(t *testing.T) {
	t.Parallel()
	flood := strings.Repeat("z", 4000)
	h := craft(t, `'zz-epic'`, `'`+flood+"\x01"+`'`)
	got := r17Findings(h.verify(false).Red)
	if len(got) == 0 {
		t.Fatal("the fixture produced no R17 finding")
	}
	for _, m := range got {
		if r, _, found := textrules.ControlRune(m); found {
			t.Errorf("a finding emitted a raw control byte (0x%02x): %q", r, m)
		}
		if run := longestRun(m, 'z'); run > textrules.SlugMax {
			t.Errorf("a finding quoted %d filler runes, past the %d-rune identifier bound: %q",
				run, textrules.SlugMax, m)
		}
	}
}

// longestRun counts the longest unbroken run of r in s, independently of any
// clip under test.
func longestRun(s string, r rune) int {
	best, cur := 0, 0
	for _, c := range s {
		if c == r {
			cur++
			if cur > best {
				best = cur
			}
			continue
		}
		cur = 0
	}
	return best
}

// TestR17PartitionMembership asserts §7's placement DIRECTLY rather than
// inferring it: R17 runs in full `verify` and in `--fast`, and is absent from
// rules.DBOnly — the set `load` runs alone, whose door §8.5 keeps bounded to
// grammar and execution posture.
func TestR17PartitionMembership(t *testing.T) {
	t.Parallel()
	h := craft(t, `'a lawful goal'`, "'\x00a lawful goal'")
	for _, fast := range []bool{false, true} {
		rep := h.verify(fast)
		if len(r17Findings(rep.Red)) == 0 {
			t.Errorf("R17 produced no red finding with fast=%v", fast)
		}
		if len(r17Findings(rep.Advisory)) != 0 {
			t.Errorf("R17 is red, never advisory (fast=%v)", fast)
		}
	}
	h.withDB(func(db *sql.DB) {
		vs, err := rules.DBOnly(context.Background(), db)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(r17Findings(vs)); n != 0 {
			t.Errorf("DBOnly returned %d R17 finding(s); R17 must not enter the load battery", n)
		}
	})
}

// TestR17DateShapePartitionAndRange pins the two things the date-shape clause
// must NOT change, asserted directly rather than inferred. The clause is red
// in BOTH partitions and still absent from rules.DBOnly, so a crafted dump
// seating a malformed anchor loads at exit 0 and the next verify — either
// partition — is what reports it. And the clause is a SHAPE check, not a range
// check: a correctly shaped far-future stamp stays green, because now() will
// write one in that year and R17 judges the writer's grammar, never the clock.
func TestR17DateShapePartitionAndRange(t *testing.T) {
	t.Parallel()
	h := craft(t, `'2026-01-01T00:00:00Z'`, `'zzzz'`)
	for _, fast := range []bool{false, true} {
		found := false
		for _, m := range r17Findings(h.verify(fast).Red) {
			if strings.Contains(m, "created_at") && strings.Contains(m, "stored timestamp form") {
				found = true
			}
		}
		if !found {
			t.Errorf("the date-shape clause produced no red finding with fast=%v", fast)
		}
	}
	h.withDB(func(db *sql.DB) {
		vs, err := rules.DBOnly(context.Background(), db)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(r17Findings(vs)); n != 0 {
			t.Errorf("DBOnly returned %d R17 finding(s); the load door stays bounded to grammar", n)
		}
	})

	shaped := craft(t, `'2026-01-01T00:00:00Z'`, `'2999-01-01T00:00:00Z'`)
	for _, fast := range []bool{false, true} {
		for _, m := range r17Findings(append(shaped.verify(fast).Red, shaped.verify(fast).Advisory...)) {
			if strings.Contains(m, "created_at") {
				t.Errorf("a correctly shaped stamp is not R17's subject (fast=%v): %q", fast, m)
			}
		}
	}
}

// requireSweepR17 is requireR17 over a close_sweep fixture: it asserts one red
// R17 finding containing `want`, ignoring the fixture's R12 noise the way
// r17Findings already does.
func requireSweepR17(t *testing.T, replacement, want string) {
	t.Helper()
	h := craftSeed(t, r17SweepSeed, `'2026-01-05'`, replacement)
	requireR17(t, h, want)
}

// TestR17CloseSweepDayShape is the store half of the amendment
// close-sweep-is-canonicalized-at-the-door-and-shaped-in-the-store. It mirrors
// TestR17RedOnePerClause's date-shape rows against the OTHER canonical form:
// epics.close_sweep holds the day `epic close` writes and the importer now
// canonicalizes to, and every other shape arrived through `load` or raw SQL.
//
// The timestamp leg is the one that discriminates the implementation: it is
// exactly the shape a predicate shared with created_at would have accepted,
// and exactly the shape the pre-amendment importer would have written.
func TestR17CloseSweepDayShape(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ replacement, want string }{
		"a close_sweep in the timestamp form": {
			replacement: `'2026-01-05T00:00:00Z'`,
			want:        "close_sweep \"2026-01-05T00:00:00Z\" is not §5's stored day form `2006-01-02`",
		},
		"a close_sweep day carrying a zone": {
			replacement: `'2026-01-05+02:00'`,
			want:        `close_sweep "2026-01-05+02:00" is not §5's stored day form`,
		},
		"a close_sweep in no date form at all": {
			replacement: `'swept'`,
			want:        `close_sweep "swept" is not §5's stored day form`,
		},
		// A day time.Parse rejects on the calendar, not on the layout — the
		// half of the judgement the parse owns rather than the reformat.
		"a close_sweep naming an impossible day": {
			replacement: `'2026-02-30'`,
			want:        `close_sweep "2026-02-30" is not §5's stored day form`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requireSweepR17(t, tc.replacement, tc.want)
		})
	}

	// The accepted leg, inverting TC-OBS-129's fifth: the day-only value that
	// clause reds for created_at is the one this column requires.
	t.Run("a day-only close_sweep is green", func(t *testing.T) {
		t.Parallel()
		h := craftSeed(t, r17SweepSeed, `'2026-01-05'`, `'2026-01-05'`)
		for _, fast := range []bool{false, true} {
			rep := h.verify(fast)
			for _, m := range r17Findings(append(rep.Red, rep.Advisory...)) {
				if strings.Contains(m, "close_sweep") {
					t.Errorf("the stored day form is not R17's subject (fast=%v): %q", fast, m)
				}
			}
		}
	})

	// The exemption leg, asserted directly and not inferred from the DDL: an
	// empty close_sweep on a non-CLOSED epic is green. A predicate that redded
	// it would red every BACKLOG epic in existence, and that is the check the
	// CHECK cannot make on the rule's behalf.
	t.Run("an empty close_sweep on a non-CLOSED epic is green", func(t *testing.T) {
		t.Parallel()
		h := craft(t, `'a lawful goal'`, `'a lawful goal'`)
		for _, fast := range []bool{false, true} {
			rep := h.verify(fast)
			for _, m := range r17Findings(append(rep.Red, rep.Advisory...)) {
				if strings.Contains(m, "close_sweep") {
					t.Errorf("an empty close_sweep is exempt (fast=%v): %q", fast, m)
				}
			}
		}
	})
}

// TestR17CloseSweepPartition is TestR17DateShapePartitionAndRange's counterpart
// for the day clause: red in BOTH partitions and absent from rules.DBOnly, so a
// crafted dump seating a malformed close_sweep still loads at exit 0 and the
// next verify — either partition — is what reports it.
func TestR17CloseSweepPartition(t *testing.T) {
	t.Parallel()
	h := craftSeed(t, r17SweepSeed, `'2026-01-05'`, `'swept'`)
	for _, fast := range []bool{false, true} {
		found := false
		for _, m := range r17Findings(h.verify(fast).Red) {
			if strings.Contains(m, "close_sweep") && strings.Contains(m, "stored day form") {
				found = true
			}
		}
		if !found {
			t.Errorf("the day-shape clause produced no red finding with fast=%v", fast)
		}
	}
	h.withDB(func(db *sql.DB) {
		vs, err := rules.DBOnly(context.Background(), db)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range r17Findings(vs) {
			if strings.Contains(m, "close_sweep") {
				t.Errorf("DBOnly reported the day clause; the load door stays bounded to grammar: %q", m)
			}
		}
	})
}

// TestR17TimestampFormInEveryStampColumn is the amendment
// the-timestamp-form-is-judged-in-every-column-that-holds-it: the four columns
// beside epics.created_at that hold §5's one stored timestamp form are judged
// by the SAME predicate, and each is asserted on its own row rather than
// inferred from the epic column's — a binding omitted from one of the four
// scans is exactly the defect a single shared assertion cannot see.
//
// Every leg is red only after the bindings land: against the pre-amendment
// tree the columns carry no ident at all, so R17 says nothing about any of them.
func TestR17TimestampFormInEveryStampColumn(t *testing.T) {
	t.Parallel()
	for col, spec := range r17StampColumns {
		for leg, mutate := range r17StampLegs {
			t.Run(col+"/"+leg, func(t *testing.T) {
				t.Parallel()
				replacement := mutate(spec.anchor)
				h := craftSeed(t, r17StampSeed, spec.anchor, replacement)
				want := spec.where + " " + strconv.Quote(strings.Trim(replacement, `'`)) +
					" is not §5's stored timestamp form `" + "2006-01-02T15:04:05Z" + "`"
				got := requireR17(t, h, want)
				for _, m := range got {
					// R16's convention: every finding says what can and cannot
					// clear it, and R17's subject is state no verb wrote.
					if !strings.Contains(m, "no verb wrote this value") {
						t.Errorf("a finding without its repair clause: %q", m)
					}
					if !utf8.ValidString(m) {
						t.Errorf("a finding is not valid UTF-8: %q", m)
					}
				}
			})
		}
	}
}

// TestR17StampColumnsPartitionAndRange is TestR17DateShapePartitionAndRange
// per column: the two things the widened clause must NOT change, asserted
// directly rather than inferred. Each malformed fixture is red under full
// `verify` AND under `--fast` while rules.DBOnly stays silent, so a crafted
// dump still loads at exit 0 and the next verify — either partition — is what
// reports it; and a correctly shaped FAR-FUTURE stamp stays green in both
// partitions, R17 judging the writer's grammar and never the clock.
func TestR17StampColumnsPartitionAndRange(t *testing.T) {
	t.Parallel()
	for col, spec := range r17StampColumns {
		t.Run(col, func(t *testing.T) {
			t.Parallel()
			h := craftSeed(t, r17StampSeed, spec.anchor, `'zzzz'`)
			for _, fast := range []bool{false, true} {
				found := false
				for _, m := range r17Findings(h.verify(fast).Red) {
					if strings.Contains(m, spec.where) &&
						strings.Contains(m, "stored timestamp form") {
						found = true
					}
				}
				if !found {
					t.Errorf("%s produced no red finding with fast=%v", col, fast)
				}
			}
			h.withDB(func(db *sql.DB) {
				vs, err := rules.DBOnly(context.Background(), db)
				if err != nil {
					t.Fatal(err)
				}
				for _, m := range r17Findings(vs) {
					if strings.Contains(m, spec.where) {
						t.Errorf("DBOnly reported %s; the load door stays bounded to grammar: %q", col, m)
					}
				}
			})

			shaped := craftSeed(t, r17StampSeed, spec.anchor, `'2999-01-01T00:00:00Z'`)
			for _, fast := range []bool{false, true} {
				rep := shaped.verify(fast)
				for _, m := range r17Findings(append(rep.Red, rep.Advisory...)) {
					if strings.Contains(m, spec.where) {
						t.Errorf("a correctly shaped stamp is not R17's subject (%s, fast=%v): %q",
							col, fast, m)
					}
				}
			}
		})
	}
}

// TestR17GreenOnTheStampSeed is the assertion that r17StampSeed's own rows are
// canonical AND lawful in every other rule's eyes: R17 says nothing about them,
// and neither do the structural rules the new rows could otherwise trip — R4 on
// the worklog row's story and seq, R8 on the events row's entity, R12 on the
// task's trail. Without it the fixtures above could be red for the wrong reason.
func TestR17GreenOnTheStampSeed(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for _, stmt := range r17StampSeed {
		h.exec(stmt)
	}
	h.regen()
	for _, fast := range []bool{false, true} {
		rep := h.verify(fast)
		if got := r17Findings(append(rep.Red, rep.Advisory...)); len(got) != 0 {
			t.Errorf("R17 fired on the lawful stamp seed (fast=%v): %v", fast, got)
		}
		for _, v := range rep.Red {
			if v.Rule == "R4" || v.Rule == "R8" || v.Rule == "R12" {
				t.Errorf("the seeded rows must leave %s silent (fast=%v): %q", v.Rule, fast, v.Message)
			}
		}
	}
}

// TestR17HostileDumpLoadsThenVerifyGoesRed is the joint assertion the
// reproduction makes: the dump is ACCEPTED by §8.5's door — the loader
// validates statement shape, not value domains — and the very next verify
// is red naming R17.
func TestR17HostileDumpLoadsThenVerifyGoesRed(t *testing.T) {
	t.Parallel()
	h := craft(t, `'zz-epic'`, `'`+strings.Repeat("z", 500)+`'`)
	rep := h.verify(false)
	if len(rep.Red) == 0 {
		t.Fatal("verify must be red after a hostile dump loads")
	}
	requireR17(t, h, "past §4's 64-rune bound")
}

// TestR17GreenOnLawfulContent: a tracker whose every row a verb could have
// written yields no R17 finding.
func TestR17GreenOnLawfulContent(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for _, stmt := range r17Seed {
		h.exec(stmt)
	}
	h.regen()
	for _, fast := range []bool{false, true} {
		rep := h.verify(fast)
		if got := r17Findings(append(rep.Red, rep.Advisory...)); len(got) != 0 {
			t.Errorf("R17 fired on lawful content (fast=%v): %v", fast, got)
		}
	}
}

// TestR17DoesNotShapeCheckTheEventsEntity is a CHARACTERIZATION test, not an
// aspiration: R17's `events` scan lists `entity` with no `ident:` function,
// so a tag-shaped artifact token — one `link archive` writes through an
// ordinary door, §4 bounding a relpath without constraining its characters —
// leaves `verify` green in both partitions. The amendment
// `the-projection-escapes-the-reference-it-prints` (task #201) closes the
// SINK by escaping that token in STATE.md; it closes no write door and adds
// no rule. Whenever that residue is closed, it lands here as a deliberate
// change to a named test rather than as a surprise.
func TestR17DoesNotShapeCheckTheEventsEntity(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for _, stmt := range r17Seed {
		h.exec(stmt)
	}
	h.exec(`INSERT INTO events (at, entity, event, detail) VALUES ` +
		`('2026-01-01T00:00:00Z', 'research:<b>evil.md', 'archive', '')`)
	h.regen()
	for _, fast := range []bool{false, true} {
		rep := h.verify(fast)
		if got := r17Findings(append(rep.Red, rep.Advisory...)); len(got) != 0 {
			t.Errorf("R17 fired on a tag-shaped events.entity (fast=%v): %v", fast, got)
		}
	}
}

// TestR17GreenOnThisRepositorysOwnDump is the population the §4 bounds were
// sized against: this tracker's own tracked dump loads and R17 has nothing to
// say about it. It reads the dump and builds elsewhere — no tracked file and
// no live instance is touched.
func TestR17GreenOnThisRepositorysOwnDump(t *testing.T) {
	t.Parallel()
	text, err := os.ReadFile(filepath.Join("..", "..", ".selftracked", "dump.sql"))
	if err != nil {
		t.Fatalf("read the tracked dump: %v", err)
	}
	parsed, err := load.Parse(text)
	if err != nil {
		t.Fatalf("the tracked dump must parse: %v", err)
	}
	// Between a schema bump landing in code and the first verb migrating the
	// tracker, the tracked dump is one version behind; build it the way the
	// load door would, through the §8.6 chain.
	if parsed.Version < schema.Version {
		parsed, err = load.MigrateCorpus(load.CorpusFromDump(parsed), parsed.Version, schema.Version, dump.TableOrder())
		if err != nil {
			t.Fatalf("the tracked dump must migrate: %v", err)
		}
	}
	path, err := load.Build(context.Background(), t.TempDir(), parsed)
	if err != nil {
		t.Fatalf("the tracked dump must build: %v", err)
	}
	db, err := schema.OpenRead(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	vs, err := rules.R17(context.Background(), db)
	if err != nil {
		t.Fatalf("R17: %v", err)
	}
	if len(vs) != 0 {
		t.Fatalf("R17 fired on this repository's own dump: %v", vs)
	}
}

// restampedDump rewrites a crafted dump's header body_sha256 over the body
// that follows it. From schema v2 the digest is the load door's outermost
// check (§8.5 step 1), so a fixture built by text surgery has to stamp it
// the way the serializer would; without it every crafted dump is refused at
// the digest and R17's state is never reached. This is the hostile author
// the digest explicitly does not defend against — which is exactly the
// actor R17's own fixtures have always played.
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
