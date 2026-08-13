package state_test

import (
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
	"github.com/Spoloborota/selftracked/internal/textrules"
)

// renderSeeded builds a scratch database, seeds it, and renders STATE.md.
func renderSeeded(t *testing.T, seed ...string) string {
	t.Helper()
	db, err := schema.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := schema.Create(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	for _, q := range seed {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	out, err := state.Render(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// longestRun counts the longest unbroken run of r, computed independently of
// every clip under test: a test that asked the clip for its own expectation
// would pass against any bound at all, including none.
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

// TestStateClipsBothSections is §11.1, which names STATE.md as a whole: the
// active-epics section and the Recent-activity one are both sinks for values
// §8.5's loader seated and no write door ever saw.
func TestStateClipsBothSections(t *testing.T) {
	t.Parallel()
	const flood = 500_000
	got := renderSeeded(t,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES `+
			`('`+strings.Repeat("s", flood)+`','`+strings.Repeat("g", flood)+`','ACTIVE','d')`,
		`INSERT INTO events (at, entity, event, detail) VALUES `+
			`('2026-01-01T00:00:00Z','#1','create','`+strings.Repeat("d", flood)+`')`,
	)
	for name, tc := range map[string]struct {
		filler rune
		want   int
	}{
		"the epic slug at its §4 bound":  {filler: 's', want: textrules.SlugMax},
		"the epic goal at the prose one": {filler: 'g', want: textrules.ProseMax},
		"events.detail at the prose one": {filler: 'd', want: textrules.ProseMax},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if run := longestRun(got, tc.filler); run != tc.want {
				t.Fatalf("%d runes rendered, want %d", run, tc.want)
			}
		})
	}
	if n := len(got); n > 16<<10 {
		t.Fatalf("STATE.md is %d bytes; three flooded values must land in kilobytes", n)
	}
	if !strings.Contains(got, textrules.ClipMark) {
		t.Fatal("a clipped value must be visibly clipped")
	}
}

// TestStateCutsOnARuneBoundary: the cut never halves a codepoint. STATE.md is
// git-tracked and contractually UTF-8 (§8.1), and R1 check 3 asserts it
// byte-equals this render — a severed rune would be permanent.
func TestStateCutsOnARuneBoundary(t *testing.T) {
	t.Parallel()
	got := renderSeeded(t,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES `+
			`('e','`+strings.Repeat("★", textrules.ProseMax+5)+`','ACTIVE','d')`,
	)
	if !utf8.ValidString(got) {
		t.Fatal("the render cut a rune in half")
	}
	if run := longestRun(got, '★'); run != textrules.ProseMax {
		t.Fatalf("%d runes rendered, want %d", run, textrules.ProseMax)
	}
}

// TestStateLeavesLawfulValuesWhole is the invariant in the other direction:
// no value a verb could have written is ever altered by this renderer, so the
// generated projection of a lawful tracker is unchanged by the bound.
func TestStateLeavesLawfulValuesWhole(t *testing.T) {
	t.Parallel()
	slug := "a" + strings.Repeat("b", textrules.SlugMax-2) + "c"
	goal := strings.Repeat("g", textrules.ProseMax)
	detail := strings.Repeat("d", textrules.ProseMax)
	got := renderSeeded(t,
		`INSERT INTO epics (slug, goal, status, created_at) VALUES `+
			`('`+slug+`','`+goal+`','ACTIVE','d')`,
		`INSERT INTO events (at, entity, event, detail) VALUES `+
			`('2026-01-01T00:00:00Z','epic:`+slug+`','epic','`+detail+`')`,
	)
	for _, whole := range []string{slug, goal, detail} {
		if !strings.Contains(got, whole) {
			t.Fatalf("a value at exactly its bound was altered by the renderer (%d runes)",
				utf8.RuneCountInString(whole))
		}
	}
	if strings.Contains(got, textrules.ClipMark) {
		t.Fatal("a lawful projection must carry no clip marker")
	}
}
