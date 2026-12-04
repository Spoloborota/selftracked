package migrate

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
)

// Verb returns §6.2's `migrate`: the one verb that migrates an older
// schema and re-dumps the shared dump for it (amendment
// a-schema-bump-is-an-explicit-act). Every other verb refuses an older
// schema `needs-migration`, naming this one.
func Verb() cli.Verb {
	return cli.Verb{
		Name: "migrate",
		Subs: []cli.Sub{{
			Arity: 0,
			Usage: "migrate [--json]",
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return run(e)
			},
			Help: cli.Help{
				Summary: "migrate an older schema and re-dump the tracked dump",
				Group:   cli.GroupRepo,
				Writes:  cli.WritesYes,
				What:    "the local database and .selftracked/dump.sql, rewritten at this binary's schema",
				Notes: "  The bump binds the team: commit the rewritten dump on its own, and every\n" +
					"  teammate needs this strk or newer to commit. With no database it builds\n" +
					"  one from the tracked dump first; with nothing to migrate it says so.\n",
				Examples: []cli.Example{
					{Cmd: "strk migrate", Out: "migrated: schema v2→v3 — " + migratedConsequence},
				},
			},
		}},
	}
}

// outcome is migrate's JSON document: what it did, between which versions.
// From is the current version for `none`, and for `re-dumped` the version the
// tracked dump had.
type outcome struct {
	Action string `json:"action"`
	From   int    `json:"from"`
	To     int    `json:"to"`
}

// buildMissing builds the database where there is none and returns the
// version of the dump it was built from; 0 where the database exists.
func buildMissing(e *cli.Env) (int, error) {
	if _, err := os.Stat(filepath.Join(DefaultDir, dbFile)); err == nil {
		return 0, nil
	}
	// No database: the tracked dump is the source, built as `load`
	// builds it — its own line, which names this verb, is not printed
	// — and the gate that run calls next then re-dumps an older one.
	built, _ := dump.TrackedHeaderVersion(DefaultDir)
	quiet := *e
	quiet.Stderr = io.Discard
	if err := load.BuildFromTracked(&quiet); err != nil {
		return 0, err //nolint:wrapcheck // load's refusal is the contract
	}
	return built, nil
}

func run(e *cli.Env) error {
	built, err := buildMissing(e)
	if err != nil {
		return err
	}
	res, err := Gate(context.Background(), DefaultDir, Mode{Migrate: true})
	if err != nil {
		return err
	}
	if res.Healed && built > 0 && built < res.To {
		// Built from an older dump and re-dumped: one migration, vK→vN.
		res = Result{Migrated: true, Redumped: true, From: built, To: res.To}
	}
	headerV, _ := dump.TrackedHeaderVersion(DefaultDir)
	out, line := report(res, headerV)
	if res.Migrated || res.Healed {
		_, _ = fmt.Fprintln(e.Stderr, notice(res))
	} else if built > 0 {
		// Built from a current dump: no migration, but not nothing either.
		line = "built " + DefaultDir + "/" + dbFile + " from the tracked dump; " + line
	}
	if e.JSON {
		return cli.EmitJSON(e, out) //nolint:wrapcheck // the encoder's prose is the contract
	}
	_, _ = fmt.Fprintln(e.Stdout, line)
	return nil
}

// report is migrate's stdout line and JSON document for one gate outcome;
// headerV is the tracked dump's version after it.
func report(res Result, headerV int) (outcome, string) {
	switch {
	case res.Migrated && res.Redumped:
		return outcome{Action: "migrated", From: res.From, To: res.To},
			fmt.Sprintf("migrated: schema v%d→v%d — %s", res.From, res.To, migratedConsequence)
	case res.Migrated:
		// §8.4 branch (6): the tracked dump was missing or did not match its
		// sidecar before the migration, so it stays as it is and the
		// divergence is reconciled first.
		return outcome{Action: "migrated-database-only", From: res.From, To: res.To},
			fmt.Sprintf("migrated: schema v%d→v%d, the database only — the tracked dump is missing or is not the one "+
				"this database last wrote or loaded, and was left as it is; strk prime names the recoveries",
				res.From, res.To)
	case res.Healed:
		return outcome{Action: "re-dumped", From: res.From, To: res.To},
			fmt.Sprintf("re-dumped: schema v%d — %s", res.To, migratedConsequence)
	case headerV > 0 && headerV < currentVersion:
		// The database is current but the tracked dump is older and this run
		// did not re-dump it: it does not match its sidecar (§8.4 branch
		// (6)), or another migrate has not re-dumped it yet.
		return outcome{Action: "none", From: currentVersion, To: currentVersion},
			fmt.Sprintf("nothing to migrate in the database, at schema v%d; the tracked dump is v%d and this run "+
				"did not rewrite it — strk prime says what remains", currentVersion, headerV)
	default:
		return outcome{Action: "none", From: currentVersion, To: currentVersion},
			fmt.Sprintf("nothing to migrate: the database is at schema v%d", currentVersion)
	}
}

// migratedConsequence is migrate's sentence after a re-dump (§8.6): the
// tracked dump now carries the new schema, which binds every teammate.
const migratedConsequence = "the tracked dump now carries the new schema; commit it on its own, " +
	"and every teammate needs this strk or newer to commit"

// notice is §8.6's stderr line, which no output-limiting flag suppresses.
func notice(res Result) string {
	if res.Healed {
		return fmt.Sprintf("strk: schema v%d re-dump completed — the database was ahead of the tracked dump, "+
			"as a load of an older dump or a migration cut before its re-dump leaves it; the dump now carries v%d",
			res.To, res.To)
	}
	return fmt.Sprintf("strk: schema migrated v%d→v%d", res.From, res.To)
}
