package verb

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/skipmarker"
)

// The marker itself — its name, its mode and its three operations — lives
// in internal/skipmarker, a leaf package: the marker is written mid-commit
// by the pre-commit hook's STRK_SKIP=1 path (via `gate skip-mark`, which
// performs no DB write) and converted into a gate-skip events row by the
// next write verb or by `load`, and those three sites must agree on what
// the marker is without depending on one another.

// GateVerb returns §6.2's `gate skip-mark`: it writes the marker the
// pre-commit skip path leaves behind, and — the contract that matters
// mid-commit — it touches no database (INV-276). The marker is transient
// and per-machine; a skip followed by no later write is visible only here
// (INV-279).
func GateVerb() cli.Verb {
	return cli.Verb{Name: "gate", Subs: []cli.Sub{{
		Name:  "skip-mark",
		Arity: 0,
		Usage: "gate skip-mark [--json]",
		Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
			return gateSkipMark(e)
		},
		Help: helpGateSkipMark,
	}}}
}

// gateSkipMark writes .selftracked/skip-pending with the skip's moment. It
// requires the instance directory to exist (a marker outside a tracker is
// meaningless) but never opens the database: the point of the marker is to
// defer the DB write out of the commit boundary.
func gateSkipMark(e *cli.Env) error {
	// The refusal is §6.1's resolution message, reconciled with the other
	// sites in the same pass DELIBERATELY (the amendment names this site's
	// divergent string and asks for an explicit choice): the first clause
	// still states this verb's own missing artifact — the directory, since
	// skip-mark never opens the database — and the advice half walks like
	// every other site, because `gate skip-mark` from a subdirectory
	// advising `init` is exactly the nested-tracker hazard.
	if _, err := os.Stat(instanceDir); err != nil {
		return &cli.CodedError{
			Code:    codeNotFound,
			Message: instance.NotFoundMessage(instanceDir),
			Status:  refusal,
		}
	}
	// A marker already pending KEEPS its moment (task #98): the recorded
	// instant is the moment of the skip the events row will describe, and a
	// second skip before the first has converted would overwrite the earlier
	// instant with the later one — silently, since one marker converts into
	// one `gate-skip` row whatever it holds. The FIRST skip is the one the
	// trail loses if this file is rewritten, so the file is not rewritten,
	// and the verb says which state it found.
	present, moment, err := skipmarker.Read(instanceDir)
	if err != nil {
		return err //nolint:wrapcheck // the marker unit's prose is already this site's prose
	}
	if !present {
		moment = now()
		if err := skipmarker.Write(instanceDir, moment); err != nil {
			return fmt.Errorf("gate skip-mark: %w", err)
		}
	}
	if e.JSON {
		return printJSON(e, map[string]any{
			jsonActionKey: "skip-mark", "at": moment, "already_pending": present,
		})
	}
	if present {
		_, _ = fmt.Fprintf(e.Stdout,
			"a gate skip is already pending from %s; the next write converts it to a gate-skip event\n", moment)

		return nil
	}
	_, _ = fmt.Fprintln(e.Stdout, "gate skip recorded; the next write converts it to a gate-skip event")

	return nil
}

// gateSkipEvent builds the events row a pending marker converts into.
func gateSkipEvent(moment string) Event {
	return Event{Entity: skipmarker.Entity, Event: "gate-skip", Detail: skipmarker.Detail(moment)}
}

// ConvertSkipMarker converts a pending marker into a gate-skip events row
// standalone — one transaction, then the §6.1 derived-file tail — and
// clears the marker. It is what `load` calls after a rebuild (INV-277's
// "or load" clause); the write-verb pipeline instead folds the same event
// into the verb's own transaction (see Write), so no write verb pays for a
// second serialization pass. A no-op when no marker is pending.
func ConvertSkipMarker(ctx context.Context) error {
	present, moment, err := skipmarker.Read(instanceDir)
	if err != nil {
		return err //nolint:wrapcheck // the marker unit's prose is already this site's prose
	}
	if !present {
		return nil
	}
	// A marker with no database to convert it into: refuse before the driver
	// is asked to open one, because a lazy sql.Open would CREATE the file at
	// SQLite's own mode — the amendment that pins 0600 governs the database
	// however it comes to exist — and the schemaless file would then fail the
	// insert and stay behind. The marker is left pending for the conversion
	// that can actually happen; this function is exported, so the caller need
	// not be `load`.
	dbPath := filepath.Join(instanceDir, dbFile)
	if _, err := os.Stat(dbPath); err != nil {
		return &cli.CodedError{
			Code:    codeNotFound,
			Message: "no " + dbPath + " here; run strk load first",
			Status:  refusal,
		}
	}
	db, err := schema.OpenWrite(dbPath)
	if err != nil {
		return fmt.Errorf("convert skip marker: %w", err)
	}
	defer func() { _ = db.Close() }()
	if err := mutateInTx(ctx, db, func(_ *sql.Tx) ([]Event, error) {
		return []Event{gateSkipEvent(moment)}, nil
	}); err != nil {
		return err
	}
	// Clear the marker immediately after the commit — before the derived-file
	// tail — so a failure in regenerateDerived cannot leave a converted event
	// AND a still-pending marker for the next write to re-convert. This
	// matches the write-verb pipeline's ordering (Write clears right after
	// mutateInTx too), so both conversion sites share one safety envelope.
	if err := skipmarker.Clear(instanceDir); err != nil {
		return err //nolint:wrapcheck // the marker unit's prose is already this site's prose
	}
	return regenerateDerived(ctx, db)
}
