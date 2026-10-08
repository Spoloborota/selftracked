package cli_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// fixtureRegistry builds the dispatcher-exercise registry the tests and
// the testscript harness share. These verbs exist ONLY in the test binary;
// the shipped registry stays exactly the §6.2 catalog (empty until S5a).
func fixtureRegistry() *cli.Registry {
	r := &cli.Registry{}
	// Registration fails only on a programmer error in this fixture, and
	// the harness has no *testing.T — a panic is the honest report.
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	must(r.Register(cli.Verb{
		Name: "probe",
		Subs: []cli.Sub{{
			Arity: 2,
			Usage: "probe A B [--note N] [--json]",
			Flags: func(fs *flag.FlagSet) { fs.String("note", "", "a note") },
			Help: cli.Help{
				Summary:  "echo two positionals and a note",
				Group:    cli.GroupRead,
				Writes:   cli.WritesNo,
				Args:     []cli.Arg{{Name: "A", Gloss: "the first token"}, {Name: "B", Gloss: "the second token"}},
				Examples: []cli.Example{{Cmd: "strk probe a b --note n", Out: "probe a b note=n json=false"}},
			},
			Run: func(e *cli.Env, pos []string, fs *flag.FlagSet) error {
				_, _ = fmt.Fprintf(e.Stdout, "probe %s %s note=%s json=%v\n",
					pos[0], pos[1], fs.Lookup("note").Value, e.JSON)
				return nil
			},
		}},
	}))
	must(r.Register(cli.Verb{
		Name: "duo",
		Subs: []cli.Sub{
			{
				Name: "add", Arity: 1, Usage: "duo add X [--json]",
				Help: cli.Help{
					Summary:  "add one thing",
					Group:    cli.GroupWrite,
					Writes:   cli.WritesYes,
					What:     "nothing real; a fixture",
					Args:     []cli.Arg{{Name: "X", Gloss: "the thing"}},
					Examples: []cli.Example{{Cmd: "strk duo add x", Out: "added x"}},
				},
				Run: func(e *cli.Env, pos []string, _ *flag.FlagSet) error {
					_, _ = fmt.Fprintf(e.Stdout, "added %s\n", pos[0])
					return nil
				},
			},
			{
				Name: "list", Arity: 0, Usage: "duo list [--json]",
				Help: cli.Help{
					Summary:  "list the things",
					Group:    cli.GroupRead,
					Writes:   cli.WritesNo,
					Examples: []cli.Example{{Cmd: "strk duo list", Out: "listed"}},
				},
				Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
					_, _ = fmt.Fprintln(e.Stdout, "listed")
					return nil
				},
			},
		},
	}))
	return r
}

// runCLI runs one invocation against the fixture registry and returns
// exit code, stdout, stderr.
func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	e := &cli.Env{Stdout: &out, Stderr: &errb}
	code := cli.Run(fixtureRegistry(), e, args)
	return code, out.String(), errb.String()
}

// usageRefusal asserts the §6.1 refusal shape — exit 2, stderr carrying
// exactly the JSON error object with code "usage" — and returns the message
// and stdout.
func usageRefusal(t *testing.T, args ...string) (string, string) {
	t.Helper()
	code, out, errb := runCLI(t, args...)
	if code != 2 {
		t.Fatalf("%v: exit %d; want 2", args, code)
	}
	var e struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(errb), &e); err != nil {
		t.Fatalf("%v: stderr %q is not the JSON error object: %v", args, errb, err)
	}
	if e.Error.Code != "usage" {
		t.Fatalf("%v: error code %q; want usage", args, e.Error.Code)
	}
	if e.Error.Message == "" {
		t.Fatalf("%v: empty error message", args)
	}
	return e.Error.Message, out
}

// wantUsage asserts the refusal shape with stdout silent.
func wantUsage(t *testing.T, args ...string) string {
	t.Helper()
	msg, out := usageRefusal(t, args...)
	if out != "" {
		t.Fatalf("%v: stdout %q; a refusal writes nothing there", args, out)
	}
	return msg
}

// wantUsagePage asserts the refusal shape of a missing required word — a
// bare strk, a two-level verb without its subverb — which also prints the
// page that names the missing word to stdout (§6.1, owner ruling H-D2).
func wantUsagePage(t *testing.T, args ...string) (string, string) {
	t.Helper()
	msg, out := usageRefusal(t, args...)
	if out == "" {
		t.Fatalf("%v: stdout empty; a missing required word prints its page", args)
	}
	return msg, out
}

func TestDispatchUsageMatrix(t *testing.T) {
	t.Parallel()

	t.Run("no-args-refused", func(t *testing.T) {
		t.Parallel()
		wantUsagePage(t)
	})
	t.Run("unknown-verb-refused", func(t *testing.T) {
		t.Parallel()
		msg := wantUsage(t, "nosuchverb")
		if !strings.Contains(msg, "nosuchverb") {
			t.Fatalf("message %q does not name the offending token", msg)
		}
	})
	t.Run("arity-too-few-refused-not-panicked", func(t *testing.T) {
		t.Parallel()
		msg := wantUsage(t, "probe", "onlyone")
		if !strings.Contains(msg, "expects 2") {
			t.Fatalf("message %q does not state the arity", msg)
		}
	})
	t.Run("leftover-args-refused-never-dropped", func(t *testing.T) {
		t.Parallel()
		msg := wantUsage(t, "probe", "a", "b", "extra")
		if !strings.Contains(msg, "extra") {
			t.Fatalf("message %q does not name the leftover token", msg)
		}
	})
	t.Run("leftover-after-flags-refused", func(t *testing.T) {
		t.Parallel()
		wantUsage(t, "probe", "a", "b", "--note", "n", "trailing")
	})
	t.Run("leading-dash-positional-refused", func(t *testing.T) {
		t.Parallel()
		// `probe --note x a` — flags mistakenly first must refuse, never
		// pop "--note" and "x" as the two positionals.
		msg := wantUsage(t, "probe", "--note", "x", "a")
		if !strings.Contains(msg, "--note") {
			t.Fatalf("message %q does not name the dash token", msg)
		}
	})
	t.Run("flag-parse-error-is-json-exit-2", func(t *testing.T) {
		t.Parallel()
		wantUsage(t, "probe", "a", "b", "--bogus")
	})
	t.Run("retired-x-corr-is-an-unknown-flag", func(t *testing.T) {
		t.Parallel()
		// The correlation hook retired with its flag: a typed --x-corr is
		// refused as any undeclared flag is, never stripped in silence.
		msg := wantUsage(t, "probe", "a", "b", "--x-corr=call=aaaaaaaaaaaa")
		if !strings.Contains(msg, "x-corr") {
			t.Fatalf("message %q does not name the flag", msg)
		}
	})
	t.Run("double-dash-honored-as-terminator", func(t *testing.T) {
		t.Parallel()
		// After the positionals, a literal -- ends flag parsing; what
		// follows is a leftover and must refuse, not silently vanish.
		wantUsage(t, "probe", "a", "b", "--", "sneaky")
	})
	t.Run("unknown-subverb-refused", func(t *testing.T) {
		t.Parallel()
		wantUsage(t, "duo", "nope")
	})
	t.Run("missing-subverb-refused", func(t *testing.T) {
		t.Parallel()
		wantUsagePage(t, "duo")
	})
}

func TestDispatchRunsAndOrder(t *testing.T) {
	t.Parallel()

	t.Run("subverb-pop-order", func(t *testing.T) {
		t.Parallel()
		// The subverb token is popped before positionals: "add" dispatches,
		// "x" is the positional — not the other way around.
		code, out, errb := runCLI(t, "duo", "add", "x")
		if code != 0 || errb != "" {
			t.Fatalf("exit %d stderr %q; want clean success", code, errb)
		}
		if out != "added x\n" {
			t.Fatalf("stdout %q", out)
		}
	})
	t.Run("subverb-arity-check", func(t *testing.T) {
		t.Parallel()
		code, out, _ := runCLI(t, "duo", "list")
		if code != 0 || out != "listed\n" {
			t.Fatalf("exit %d stdout %q", code, out)
		}
		wantUsage(t, "duo", "list", "surplus")
		wantUsage(t, "duo", "add")
	})
	t.Run("json-flag-reaches-the-verb", func(t *testing.T) {
		t.Parallel()
		code, out, _ := runCLI(t, "probe", "a", "b", "--json")
		if code != 0 || !strings.Contains(out, "json=true") {
			t.Fatalf("exit %d stdout %q; --json did not reach the verb", code, out)
		}
	})
}

func TestHelpIsAStdoutPageAtExit0(t *testing.T) {
	t.Parallel()

	// The bare word "help" is a dispatcher token (amendment
	// help-is-a-page-and-a-refusal-points-at-it): §6.1 recognises it in the
	// verb and subverb slots only, and registration refuses it as a verb or
	// subverb name, so it can shadow no verb.
	cases := [][]string{
		{"help"},
		{"-h"},
		{"--help"},
		{"help", "probe"},
		{"help", "refs"},
		{"probe", "-h"},
		{"probe", "a", "b", "-h"},
		{"duo", "-h"},
		{"duo", "help"},
	}
	for _, args := range cases {
		code, out, errb := runCLI(t, args...)
		if code != 0 {
			t.Errorf("%v: exit %d; help is not an error", args, code)
		}
		if errb != "" {
			t.Errorf("%v: stderr %q; help writes to stdout", args, errb)
		}
		if !strings.HasPrefix(out, "strk ") {
			t.Errorf("%v: stdout %q does not open a help page", args, out)
		}
	}
}

// TestEveryRegisteredVerbHasJSON is the structural §6.1 guarantee: the
// registry wires --json, so no registered verb — present or future — can
// lack it. Enumerating the registry is what makes this a property of the
// mechanism rather than a per-verb review item.
func TestEveryRegisteredVerbHasJSON(t *testing.T) {
	t.Parallel()

	r := fixtureRegistry()
	for _, v := range r.Verbs() {
		for i := range v.Subs {
			var e cli.Env
			fs := cli.FlagSetForTest(v, &v.Subs[i], &e.JSON)
			if fs.Lookup("json") == nil {
				t.Errorf("%s %s: no --json flag", v.Name, v.Subs[i].Name)
			}
		}
	}
}

// TestSiblingSubverbElision checks the declaration mechanism §6.2's
// elision rule rides on: every sub declares its own statically known
// arity, the registry exposes them for audit, and a sibling set shaped
// like the catalog's (`epic …` — every sub takes SLUG except `list`)
// expresses that shape directly. Per-verb conformance with the printed
// catalog re-proves at each verb stage's close; this pins the mechanism.
func TestSiblingSubverbElision(t *testing.T) {
	t.Parallel()

	r := fixtureRegistry()
	var duo *cli.Verb
	for _, v := range r.Verbs() {
		if v.Name == "duo" {
			duo = v
		}
	}
	if duo == nil {
		t.Fatal("fixture verb duo not registered")
	}
	arities := map[string]int{}
	for i := range duo.Subs {
		arities[duo.Subs[i].Name] = duo.Subs[i].Arity
	}
	if arities["add"] != 1 || arities["list"] != 0 {
		t.Fatalf("declared arities %v; the elision exception (list takes none) must be declarable per sub", arities)
	}
}
