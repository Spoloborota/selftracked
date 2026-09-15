package verb

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/schema"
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
		Help: helpState,
	}}}
}

func stateRun(e *cli.Env) error {
	ctx := context.Background()
	err := Read(ctx, func(ctx context.Context, db *sql.DB) error {
		w := derivedWriter()
		// STATE.md is a durable artifact, so its whole render reads one
		// instant (§3.1): all three of the render's query passes run inside
		// one deferred read transaction, which is why the render and the file
		// write are taken one at a time here instead of as one State call.
		tx, err := schema.BeginRead(ctx, db)
		if err != nil {
			return fmt.Errorf("state: %w", err)
		}
		atSeam(seamStateOpen, tx)
		text, rerr := w.RenderState(ctx, tx)
		// The read pass is over, so the SHARED lock goes back NOW — before
		// the staged write below, which creates a temp file, writes it and
		// renames it on whatever filesystem the repository lives on. A defer
		// would hold the lock across all three.
		_ = tx.Rollback()
		atSeam(seamStateClosed, tx)
		if rerr != nil {
			return rerr //nolint:wrapcheck // wrapTail applied this tail's own prose already
		}
		return w.WriteStateText(text)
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
