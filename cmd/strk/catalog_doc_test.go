package main

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verb"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// TestGeneratedPromptListsEveryVerb keeps the generated PROMPT.md honest
// about the closed verb set. The catalog there is prose, so it drifts
// silently as stages add verbs — the pre-publication audit found `gate` and
// `import` missing from it, in a file every adopter reads as authoritative.
// Comparing the generated file against the registry the binary actually
// installs is what stops the next omission.
func TestGeneratedPromptListsEveryVerb(t *testing.T) {
	text, catalog := generatedPrompt(t)
	var missing []string
	for _, v := range catalog {
		// A verb may appear bare (`prime`) or opening a signature
		// (`create --title T …`); both start with a backtick + name.
		if !strings.Contains(text, "`"+v.Name+"`") &&
			!strings.Contains(text, "`"+v.Name+" ") {
			missing = append(missing, v.Name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("PROMPT.md's verb catalog omits %v; it is generated, so fix the template", missing)
	}
}

// TestGeneratedPromptListsEverySubAndFlag carries the same comparison one
// level down: every registered subverb opens a code span of the generated
// PROMPT.md, and every flag its FlagSet declares stands in a span that the
// subverb opens. The verb-name check above could not see what a measurement
// of 2026-10-01 found — `verify --install`, `stale --quiet` and `init
// --force` absent from the catalog, the first for four weeks, and two
// `telemetry` subverbs absent altogether — because a verb listed without one
// of its flags still lists the verb.
//
// It compares the SET of subverbs and flags, not the spelling of a
// signature: a placeholder's name and the order of the flags are the
// catalog's own. `--json` is not looked for, the registry adding it to every
// verb outside the FlagSet a sub declares. A flag declared only to be
// refused — its description opens with "retired" — is not one the catalog
// offers, and is skipped by that word rather than by a list kept here.
//
// Its limits: a flag counts as listed when ANY span the command opens
// carries it, prose spans included, and a command's spans include those of
// a longer form it prefixes (`link archive …` under `link`). It proves that
// nothing is missing, not that each signature is spelled right.
func TestGeneratedPromptListsEverySubAndFlag(t *testing.T) {
	text, catalog := generatedPrompt(t)

	// A span is found from its opening: a backtick, the command, then a
	// space or the closing backtick. Pairing every backtick of the document
	// instead would let one stray backtick shift every pair behind it.
	opened := func(command string) []string {
		var out []string
		rest := text
		for {
			at := strings.Index(rest, "`"+command)
			if at < 0 {
				return out
			}
			rest = rest[at+1:]
			body, _, closed := strings.Cut(rest, "`")
			if !closed {
				return out
			}
			span := strings.Join(strings.Fields(body), " ")
			if span == command || strings.HasPrefix(span, command+" ") {
				out = append(out, span)
			}
		}
	}
	names := func(span string) map[string]bool {
		out := map[string]bool{}
		for _, m := range regexp.MustCompile(`--([a-z][a-z-]*)`).FindAllStringSubmatch(span, -1) {
			out[m[1]] = true
		}
		return out
	}

	for _, v := range catalog {
		for i := range v.Subs {
			sub := &v.Subs[i]
			command := strings.TrimSpace(v.Name + " " + sub.Name)
			mine := opened(command)
			if len(mine) == 0 {
				t.Errorf("PROMPT.md's catalog has no code span opening with %q; it is generated, so fix the template", command)
				continue
			}
			listed := map[string]bool{}
			for _, span := range mine {
				for name := range names(span) {
					listed[name] = true
				}
			}
			if sub.Flags == nil {
				continue
			}
			fs := flag.NewFlagSet(command, flag.ContinueOnError)
			sub.Flags(fs)
			fs.VisitAll(func(f *flag.Flag) {
				if !listed[f.Name] && !strings.HasPrefix(f.Usage, "retired") {
					t.Errorf("PROMPT.md's catalog lists %q without --%s; it is generated, so fix the template", command, f.Name)
				}
			})
		}
	}
}

// generatedPrompt runs `init` in a scratch directory with the catalog run()
// installs and hands back the PROMPT.md it wrote beside that catalog — a
// verb absent from it does not exist.
func generatedPrompt(t *testing.T) (string, []cli.Verb) {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)

	base := []cli.Verb{dump.Verb(), load.Verb(verb.ConvertSkipMarker), verify.Verb(), scaffold.Verb()}
	catalog := make([]cli.Verb, 0, len(base)+len(verb.Verbs()))
	catalog = append(catalog, base...)
	catalog = append(catalog, verb.Verbs()...)

	reg := &cli.Registry{}
	for _, v := range catalog {
		if err := reg.Register(v); err != nil {
			t.Fatal(err)
		}
	}
	env := &cli.Env{Stdout: &discard{}, Stderr: &discard{}}
	if code := cli.Run(reg, env, []string{"init"}); code != 0 {
		t.Fatalf("init exited %d", code)
	}

	prompt, err := os.ReadFile(filepath.Join(dir, "PROMPT.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(prompt), catalog
}

type discard struct{}

func (*discard) Write(p []byte) (int, error) { return len(p), nil }
