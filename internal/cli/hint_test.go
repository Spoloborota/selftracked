package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// hintBound is §6.1's hint bound in bytes, spelled here independently of the
// dispatcher's own constant for the reason argvBound is: a test that read the
// bound from the code under test would pass against any bound at all.
const hintBound = 120

// hintRegistry holds three fixture verbs: one refusing with the hint its
// caller hands it, one refusing with none, and one epic-naming door whose
// refusal goes through respell's rebuild.
func hintRegistry() *cli.Registry {
	r := &cli.Registry{}
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	must(r.Register(cli.Verb{
		Name: "hinted",
		Subs: []cli.Sub{{
			Arity: 1,
			Usage: "hinted HINT [--json]",
			Help: cli.Help{
				Summary:  "refuse with the hint it is given",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Args:     []cli.Arg{{Name: "HINT", Gloss: "the hint the refusal carries"}},
				Examples: []cli.Example{{Cmd: "strk hinted docs/v0-spec.md"}},
			},
			Run: func(_ *cli.Env, pos []string, _ *flag.FlagSet) error {
				return cli.Usage("refused").WithHint(pos[0])
			},
		}},
	}))
	must(r.Register(cli.Verb{
		Name: "plain",
		Subs: []cli.Sub{{
			Usage: "plain [--json]",
			Help: cli.Help{
				Summary:  "refuse with no hint",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Examples: []cli.Example{{Cmd: "strk plain"}},
			},
			Run: func(_ *cli.Env, _ []string, _ *flag.FlagSet) error {
				return cli.Usage("refused")
			},
		}},
	}))
	must(r.Register(cli.Verb{
		Name: "ep",
		Subs: []cli.Sub{{
			Arity:    1,
			Usage:    "ep SLUG [--json]",
			EpicSlug: true,
			Help: cli.Help{
				Summary:  "refuse naming the epic it was given",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Args:     []cli.Arg{{Name: "SLUG", Gloss: "an epic slug, or epic:SLUG"}},
				Examples: []cli.Example{{Cmd: "strk ep epic:ghost"}},
			},
			Run: func(_ *cli.Env, pos []string, _ *flag.FlagSet) error {
				return &cli.CodedError{
					Code: "not-found", Message: fmt.Sprintf("no epic %q", pos[0]),
					Status: 1, Hint: "strk help refs",
				}
			},
		}},
	}))
	// once marks a flag whose value accepts exactly one Set: the parse takes
	// `epic:SLUG`, and the strip's own Set of the bare slug is then refused —
	// the one way to reach the dispatcher's failed-strip refusal.
	must(r.Register(cli.Verb{
		Name: "once",
		Subs: []cli.Sub{{
			Usage:     "once [--epic SLUG] [--json]",
			Flags:     func(fs *flag.FlagSet) { fs.Var(&onceValue{}, "epic", "an epic slug, settable once") },
			EpicFlags: []string{"epic"},
			Help: cli.Help{
				Summary:  "accept --epic once",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Examples: []cli.Example{{Cmd: "strk once --epic my-epic"}},
			},
			Run: func(_ *cli.Env, _ []string, _ *flag.FlagSet) error { return nil },
		}},
	}))
	return r
}

// errAlreadySet is onceValue's refusal of a second Set.
var errAlreadySet = errors.New("already set")

// onceValue is a flag value that refuses a second Set.
type onceValue struct {
	value string
	set   bool
}

func (o *onceValue) String() string {
	if o == nil {
		return ""
	}
	return o.value
}

func (o *onceValue) Set(s string) error {
	if o.set {
		return errAlreadySet
	}
	o.value, o.set = s, true
	return nil
}

// errorDoc is the §6.1 error object with the hint as a pointer, so an absent
// key and an empty value are distinguishable.
type errorDoc struct {
	Error struct {
		Code    string  `json:"code"`
		Message string  `json:"message"`
		Hint    *string `json:"hint"`
	} `json:"error"`
}

// runHinted runs one invocation against hintRegistry and returns the exit,
// the raw stderr and its decoded error object.
func runHinted(t *testing.T, args ...string) (int, string, errorDoc) {
	t.Helper()
	var out, errb bytes.Buffer
	status := cli.Run(hintRegistry(), &cli.Env{Stdout: &out, Stderr: &errb}, args)
	var doc errorDoc
	if err := json.Unmarshal(errb.Bytes(), &doc); err != nil {
		t.Fatalf("%v: stderr %q is not the JSON error object: %v", args, errb.String(), err)
	}
	return status, errb.String(), doc
}

// TestEmitErrorBoundsTheHint: a hint inside the bound is written as given; one
// past it, or of a shape the bound forbids, is omitted — never truncated.
func TestEmitErrorBoundsTheHint(t *testing.T) {
	atBound := "strk help " + strings.Repeat("a", hintBound-len("strk help "))
	for _, tc := range []struct {
		name string
		hint string
		kept bool
	}{
		{"a strk command", "strk help", true},
		{"a repository-relative filename", "docs/v0-spec.md", true},
		{"a command at exactly the bound", atBound, true},
		{"a command one byte past the bound", atBound + "a", false},
		{"an absolute path", "/etc/passwd", false},
		{"a path leaving the repository", "../outside", false},
		{"narration", "run strk help first", false},
		{"a control byte", "strk help\nstrk list", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, raw, doc := runHinted(t, "hinted", tc.hint)
			if status != 2 || doc.Error.Code != "usage" || doc.Error.Message != "refused" {
				t.Fatalf("exit %d, error %+v; want 2 usage refused", status, doc.Error)
			}
			if !tc.kept {
				if doc.Error.Hint != nil || strings.Contains(raw, `"hint"`) {
					t.Fatalf("an out-of-bound hint must be omitted: %q", raw)
				}
				return
			}
			if doc.Error.Hint == nil || *doc.Error.Hint != tc.hint {
				t.Fatalf("a bounded hint must be written as given (%q): %q", tc.hint, raw)
			}
		})
	}
}

// TestEmptyHintIsOmitted: a refusal without a hint keeps the two-field object
// byte for byte, so every caller parsing today's shape reads the same bytes.
func TestEmptyHintIsOmitted(t *testing.T) {
	status, raw, _ := runHinted(t, "plain")
	if want := `{"error":{"code":"usage","message":"refused"}}` + "\n"; status != 2 || raw != want {
		t.Fatalf("exit %d, stderr %q; want 2 and %q", status, raw, want)
	}
}

// TestRespellKeepsTheHint: respell rebuilds a refusal to restore the caller's
// `epic:` spelling, and the rebuilt refusal must still carry its hint.
func TestRespellKeepsTheHint(t *testing.T) {
	status, raw, doc := runHinted(t, "ep", "epic:ghost")
	if status != 1 || doc.Error.Message != `no epic "epic:ghost"` {
		t.Fatalf("exit %d, stderr %q; want 1 and the respelled message", status, raw)
	}
	if doc.Error.Hint == nil || *doc.Error.Hint != "strk help refs" {
		t.Fatalf("the respelled refusal lost its hint: %q", raw)
	}
}

// TestAFailedEpicFlagStripPointsAtTheSubPage: when the strip cannot set a
// marked flag to its bare slug, the dispatcher's usage refusal carries the
// sub's page as its hint (the normalizeEpicFlags site).
func TestAFailedEpicFlagStripPointsAtTheSubPage(t *testing.T) {
	status, raw, doc := runHinted(t, "once", "--epic", "epic:demo")
	if status != 2 || doc.Error.Code != "usage" {
		t.Fatalf("exit %d, stderr %q; want 2 and code usage", status, raw)
	}
	if doc.Error.Hint == nil || *doc.Error.Hint != "strk help once" {
		t.Fatalf("the failed strip does not point at the sub's page: %q", raw)
	}
}
