package scaffold

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// Verb returns the §6.2 `init [--force]` catalog entry (full contract §9).
func Verb() cli.Verb {
	var force bool
	return cli.Verb{
		Name: "init",
		Subs: []cli.Sub{{
			Arity: 0,
			Usage: "init [--force] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&force, "force", false, "reinitialize over an existing tracker")
			},
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return run(e, force)
			},
			Help: cli.Help{
				Summary: "scaffold .selftracked/",
				Group:   cli.GroupRepo,
				Writes:  cli.WritesYes,
				What:    "the .selftracked/ scaffold: database, dump, hooks, ignore file, seeded roots",
				Examples: []cli.Example{
					{Cmd: "strk init", Out: "initialized selftracked in .selftracked/ — run strk verify"},
					{Cmd: "strk init --force"},
				},
			},
		}},
	}
}

// refusal gives init's three refusals their codes: each is a call that was
// understood and correctly denied, so each exits 1 (section 6.1) under a
// token a script can key on. Any other error passes through unchanged and
// is an environment fault.
func refusal(err error) error {
	if ex, ok := errors.AsType[*existsError](err); ok {
		return &cli.CodedError{Code: "exists", Message: ex.Error(), Status: 1}
	}
	if clone, ok := errors.AsType[*cloneError](err); ok {
		return &cli.CodedError{Code: "clone", Message: clone.Error(), Status: 1}
	}
	if nr, ok := errors.AsType[*notRegularError](err); ok {
		return &cli.CodedError{Code: "not-regular", Message: nr.Error(), Status: 1}
	}
	return err
}

func run(e *cli.Env, force bool) error {
	ctx := context.Background()
	if err := writeScaffold(ctx, ".", force); err != nil {
		return refusal(err)
	}
	hooks := hookActivation(ctx, ".")
	if e.JSON {
		// Both lines of the text arm, as fields: what was created, and the
		// per-machine hook activation the second line spells out. The
		// `preserved` field stays (§9, the re-homed `init-names-what-it-
		// preserved` contract) and is always an empty array, never null:
		// the narrowed init writes into no adopter-owned file, so it has
		// nothing to preserve.
		return cli.EmitJSON(e, map[string]any{ //nolint:wrapcheck // the encoder's prose is the contract
			"initialized": instanceDir, "forced": force, "hooks": hooks,
			"preserved": []string{},
		})
	}
	_, _ = fmt.Fprintln(e.Stdout, "initialized selftracked in .selftracked/ — run strk verify")
	_, _ = fmt.Fprintln(e.Stdout, hooks)
	_, _ = fmt.Fprintln(e.Stdout, journalLine)
	_, _ = fmt.Fprintln(e.Stdout, singleWriterLine)
	return nil
}

// journalLine is §9's one line naming the journal at init: where it lives,
// what it keeps of free text, and the switch that stops it (§6.1).
const journalLine = "Each strk call is journalled locally under .selftracked/journal/ " +
	"(free-text flags as length and digest only); stop it with: strk telemetry off"

// singleWriterLine is §9's line stating the single-writer thesis (§17):
// two branches that both write the tracker conflict on every pair of
// writes, so the adopter hears it before a second writer exists (#416).
const singleWriterLine = "One writer at a time: two branches that both write the tracker " +
	"conflict on every pair of writes"
