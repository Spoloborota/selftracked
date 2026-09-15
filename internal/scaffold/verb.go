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
				Summary: "scaffold .selftracked/ and the agent contract files",
				Group:   cli.GroupRepo,
				Writes:  cli.WritesYes,
				What:    "the .selftracked/ scaffold and the agent contract files",
				Examples: []cli.Example{
					{Cmd: "strk init", Out: "initialized selftracked in .selftracked/ — run strk verify"},
					{Cmd: "strk init --force"},
				},
			},
		}},
	}
}

func run(e *cli.Env, force bool) error {
	ctx := context.Background()
	preserved, err := writeScaffold(ctx, ".", force)
	if err != nil {
		var ex *existsError
		if errors.As(err, &ex) {
			return &cli.CodedError{Code: "exists", Message: ex.Error(), Status: 1}
		}
		var clone *cloneError
		if errors.As(err, &clone) {
			return &cli.CodedError{Code: "clone", Message: clone.Error(), Status: 1}
		}
		return err
	}
	hooks := hookActivation(ctx, ".")
	if preserved == nil {
		preserved = []string{}
	}
	if e.JSON {
		// Both lines of the text arm, as fields: what was created, and the
		// per-machine hook activation the second line spells out. The
		// machine arm states the same run the text arm warns about, so
		// `preserved` is always present — an empty array, never null.
		return cli.EmitJSON(e, map[string]any{ //nolint:wrapcheck // the encoder's prose is the contract
			"initialized": instanceDir, "forced": force, "hooks": hooks,
			"preserved": preserved,
		})
	}
	_, _ = fmt.Fprintln(e.Stdout, "initialized selftracked in .selftracked/ — run strk verify")
	_, _ = fmt.Fprintln(e.Stdout, hooks)
	if len(preserved) > 0 {
		_, _ = fmt.Fprintln(e.Stdout, preservedNotice(preserved))
	}
	return nil
}
