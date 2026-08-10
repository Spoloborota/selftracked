package verb

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// stateFile is the generated projection at the repo root (§9), a sibling of
// .selftracked, not a file inside it. Its bytes, its mode and its staged
// write belong to the derived writer, which every regenerating path shares.
const stateFile = "STATE.md"

// StateVerb returns §6.2's `state`: it regenerates STATE.md from the DB via
// the deterministic renderer (INV-274). Read-only against tracker state — it
// opens the DB read-only, renders, and writes the one tracked file; no DB
// mutation, so it does not run the write pipeline.
func StateVerb() cli.Verb {
	return cli.Verb{Name: nameState, Subs: []cli.Sub{{
		Arity: 0,
		Usage: nameState + " [--json]",
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return stateRun(e)
		},
	}}}
}

func stateRun(e *cli.Env) error {
	ctx := context.Background()
	err := Read(ctx, func(ctx context.Context, db *sql.DB) error {
		return derivedWriter().State(ctx, db)
	})
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(instanceDir), stateFile)
	if e.JSON {
		return printJSON(e, map[string]string{"wrote": path, jsonActionKey: nameState})
	}
	_, _ = fmt.Fprintln(e.Stdout, "wrote", path)
	return nil
}
