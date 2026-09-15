package verb

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/rules"
)

// TestStoryRouteClause pins the composed text for every status
// StoryToOffer can return. The whole string is compared, not a substring:
// the clause's value is that an agent can read the state and the command
// in one line, and an assertion on fragments would pass a reordering that
// destroys exactly that.
func TestStoryRouteClause(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		story rules.Story
		want  string
	}{
		"PLANNED names ready then start": {
			story: rules.Story{ID: "S1", Status: rules.StoryPlanned},
			want: `; story "S1" of epic "wl" is PLANNED` +
				` — story ready "wl" "S1", then story start "wl" "S1"`,
		},
		"READY names start alone": {
			story: rules.Story{ID: "S2", Status: rules.StoryReady},
			want:  `; story "S2" of epic "wl" is READY — story start "wl" "S2"`,
		},
		"BLOCKED names unblock, with its required flag, then start": {
			story: rules.Story{ID: "S3", Status: rules.StoryBlocked},
			want: `; story "S3" of epic "wl" is BLOCKED` +
				` — story unblock "wl" "S3" --resolution TEXT, then story start "wl" "S3"`,
		},
		"IN-PROGRESS names done, not another start": {
			story: rules.Story{ID: "S4", Status: rules.StoryInProgress},
			want: `; story "S4" of epic "wl" is IN-PROGRESS and already holds the WIP slot` +
				` — story done "wl" "S4" --commits RANGE --gate G writes the episode`,
		},
		// The default branch, unreachable through StoryToOffer. Its comment
		// claims it degrades to the head; this is that claim under test.
		"an unknown status degrades to the head with no route": {
			story: rules.Story{ID: "S5", Status: "TELEPORTED"},
			want:  `; story "S5" of epic "wl" is TELEPORTED`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := storyRouteClause("wl", tc.story); got != tc.want {
				t.Errorf("storyRouteClause:\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// TestStoryRouteClauseNeverPromisesStartToItself: an IN-PROGRESS story
// already holds the WIP slot, so naming `story start` for it would be a
// command that cannot succeed. The other three branches may promise it
// only because StoryToOffer sorts IN-PROGRESS first (see its doc comment),
// which is what makes the slot free whenever they are reached.
func TestStoryRouteClauseNeverPromisesStartToItself(t *testing.T) {
	t.Parallel()
	got := storyRouteClause("wl", rules.Story{ID: "S1", Status: rules.StoryInProgress})
	if strings.Contains(got, "story start") {
		t.Errorf("the IN-PROGRESS clause names story start, which the WIP index refuses: %s", got)
	}
	for _, st := range []string{rules.StoryPlanned, rules.StoryReady, rules.StoryBlocked} {
		clause := storyRouteClause("wl", rules.Story{ID: "S1", Status: st})
		if !strings.Contains(clause, `story start "wl" "S1"`) {
			t.Errorf("the %s clause must reach story start: %s", st, clause)
		}
	}
}

// TestDeadZoneClause pins the one branch that involves the owner: both
// sanctioned routes named, and the story route marked a scope change that
// is the owner's call (§6.2).
func TestDeadZoneClause(t *testing.T) {
	t.Parallel()
	want := `; epic "wl" has no story in a non-terminal status` +
		` — a new story (story add "wl" --title T, then story ready and story start)` +
		` is a scope change and the owner's call;` +
		` work that does not advance this epic's goal is a standalone task (create --title T)`
	if got := deadZoneClause("wl"); got != want {
		t.Errorf("deadZoneClause:\n got %s\nwant %s", got, want)
	}
}

// TestRouteClausesEscapeHostileIdentifiers: neither a slug nor a story id
// is shape-constrained enough to trust at this layer. `epics.slug` carries
// no CHECK, `stories.id`'s CHECK is `GLOB 'S[0-9]*'` (unconstrained after
// the first digit), and `load` replays a dump into those tables under the
// schema's CHECKs alone -- so both can carry bidi and format characters
// into a message another agent reads even though `epic create` and `import`
// now apply the section 4 grammar on the way in.
// Every interpolation is %q, which renders them as escapes.
//
// The property asserted is the one that matters to the reader of the
// message: no unprintable rune survives into it. Testing for the literal
// escape text instead would need the raw runes in this file, and a source
// file must not carry the characters it exists to prove are removed --
// hence rune(0x202E) rather than a string literal.
func TestRouteClausesEscapeHostileIdentifiers(t *testing.T) {
	t.Parallel()
	// U+202E RIGHT-TO-LEFT OVERRIDE reverses the display of everything
	// after it; U+200B is an invisible separator. Both are schema-legal in
	// a slug, and in a story id after the first digit.
	rtlOverride, zeroWidth := string(rune(0x202E)), string(rune(0x200B))
	hostileSlug := "ev" + rtlOverride + "il"
	hostileID := "S1" + zeroWidth + "-x"
	clauses := map[string]string{
		"story clause": storyRouteClause(hostileSlug,
			rules.Story{ID: hostileID, Status: rules.StoryReady}),
		"dead zone clause": deadZoneClause(hostileSlug),
		"story id in a benign epic": storyRouteClause("wl",
			rules.Story{ID: hostileID, Status: rules.StoryReady}),
	}
	for name, got := range clauses {
		for _, r := range got {
			// The em-dash the clause joins on is printable; a format or
			// control rune is not, and is what %q had to remove.
			if !unicode.IsPrint(r) {
				t.Errorf("%s carries the unprintable rune %U: %+q", name, r, got)
			}
		}
		// Escaped, not dropped: the identifier is still legible.
		if !strings.Contains(got, strconv.Quote(hostileSlug)) &&
			!strings.Contains(got, strconv.Quote(hostileID)) {
			t.Errorf("%s contains neither identifier in its quoted form: %+q", name, got)
		}
	}
}

// TestWorklogAddScreensPositionalSlug: SLUG is an argument like any other —
// it reaches `worklog.epic` and the refusal messages — and it was the one
// `worklog add` passed to the write path without §8.1's control-character
// gate (task #63). The assertion is on the CODE, not merely on failure:
// without the gate the call still errors (the seeded instance holds no such
// epic), so `err != nil` alone would pass on a revert while `control-chars`
// would not.
func TestWorklogAddScreensPositionalSlug(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	seedInstance(t, dir)

	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	// A newline in a stored value would break the dump's one-line-per-row
	// grammar; the rune is built rather than written so this file does not
	// carry the byte it exists to prove is refused.
	err := worklogAdd(e, "wl"+string(rune(0x0a))+"injected", "V-1", storyDone, "", "", "", "", 0)

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != codeControlChars {
		t.Fatalf("a control character in SLUG must refuse with control-chars, got %v", err)
	}
	if !strings.Contains(coded.Message, "SLUG") {
		t.Errorf("the refusal must name the offending argument: %q", coded.Message)
	}
}

// TestWorklogAddMissingFlagsNamesTheSlugReading (task #286): `worklog add 1`
// without --story and --state says its positional was read as the epic slug,
// and points at the verb's page.
func TestWorklogAddMissingFlagsNamesTheSlugReading(t *testing.T) {
	t.Parallel()

	e := &cli.Env{Stdout: &strings.Builder{}, Stderr: &strings.Builder{}}
	err := worklogAdd(e, "1", "", "", "", "", "", "", 0)

	var coded *cli.CodedError
	if !errors.As(err, &coded) || coded.Code != "usage" {
		t.Fatalf("want a usage refusal, got %v", err)
	}
	const want = `worklog add requires --story and --state; "1" was read as the epic slug`
	if coded.Message != want {
		t.Errorf("message %q, want %q", coded.Message, want)
	}
	if coded.Hint != "strk help worklog add" {
		t.Errorf("hint %q, want %q", coded.Hint, "strk help worklog add")
	}
}
