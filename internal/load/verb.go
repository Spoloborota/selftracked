package load

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/derived"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

const (
	instanceDir = instance.DirName
	dbFile      = "db.sqlite"
	dumpFile    = "dump.sql"
)

// Converter converts a pending gate-skip marker into its events row. The
// catalog's composition root supplies it (verb.ConvertSkipMarker): the
// conversion belongs to the write pipeline, and a loader that imported the
// write pipeline to reach one function would invert the layering §8 states.
type Converter func(ctx context.Context) error

// errNoConverter names the wiring defect a nil Converter is: a build of the
// catalog that lost the conversion, refused at the door rather than at the
// call site.
var errNoConverter = errors.New("load: no gate-skip converter wired")

// Verb returns the §6.2 `load [--force]` catalog entry. convert is the
// pending-marker converter run after a successful rebuild.
func Verb(convert Converter) cli.Verb {
	var force bool
	return cli.Verb{
		Name: "load",
		Subs: []cli.Sub{{
			Arity: 0,
			Usage: "load [--force] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&force, "force", false, "replace an existing local database")
			},
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return run(e, force, convert)
			},
			Help: cli.Help{
				Summary: "rebuild the database from the tracked dump.sql",
				Group:   cli.GroupRepo,
				Writes:  cli.WritesYes,
				What:    "the local database, rebuilt from the tracked dump",
				Notes: "  An existing local database is refused without --force; with it, stderr\n" +
					"  counts what is discarded before the replace.\n",
				Examples: []cli.Example{
					{Cmd: "strk load", Out: "loaded .selftracked/db.sqlite from .selftracked/dump.sql"},
					{Cmd: "strk load --force"},
				},
			},
		}},
	}
}

// noDumpMessage is §6.1's resolution refusal with this site's own first
// clause: a missing DUMP is a different fact from a missing database, and
// this message never advised `init` — but run from a subdirectory it still
// owes the reader the root the walk found (amendment
// `resolution-names-the-root-it-found`), and with it the same
// physical-distance hint the shared refusal carries.
func noDumpMessage(dumpPath string) string {
	msg := "no " + dumpPath + " to load"
	if root := instance.AncestorTracker(); root != "" {
		msg += "; a tracker exists at " + root +
			" — run strk from that directory" + instance.PhysicalHint
	}
	return msg
}

func run(e *cli.Env, force bool, convert Converter) error {
	// The seam is a function value, so the type pins its arity and nothing
	// else: a catalog built without a converter would otherwise panic at the
	// call below — after land has already replaced the database.
	if convert == nil {
		return errNoConverter
	}
	dir := instanceDir
	dumpPath := filepath.Join(dir, dumpFile)
	text, err := readTrackedDump(dumpPath)
	if err != nil {
		return err
	}

	ctx := context.Background()
	dbPath := filepath.Join(dir, dbFile)
	_, statErr := os.Stat(dbPath)
	exists := statErr == nil
	if err := refuseUnforcedReplace(dbPath, exists, force); err != nil {
		return err
	}

	// The parse runs BEFORE the discard announcement (task #98), and since
	// task #186 the whole §8.5 gate battery does too: the announcement is
	// printed inside land, after Build has returned and immediately before
	// the atomic rename, so no gate can refuse after it has been made
	// (§8.3, amendment `the-discard-is-announced-only-once-nothing-can-refuse`).
	// It used to be printed at the top: a dump that a gate then refused left
	// the sentence standing over a database that was never touched, so the
	// one message the operator had said the opposite of what happened.
	parsed, err := parseAndMigrate(e, text)
	if err != nil {
		return err
	}
	if err := land(ctx, e, dir, dbPath, text, parsed, exists); err != nil {
		return err
	}
	// A gate skip recorded before this load (§6.2) is converted now: load
	// is "what runs after a divergence", and INV-277 names it as the marker
	// converter alongside the next write verb. The conversion re-dumps, so
	// the freshly loaded state gains one local unsynced event — exactly the
	// skip that had not yet reached the tracked history. The converter is
	// handed in by the composition root: the marker's own unit is
	// internal/skipmarker, but the conversion writes an events row through
	// the write pipeline, which lives in internal/verb — a package the
	// loader must not depend on (it is what `load` rebuilds for).
	if err := convert(ctx); err != nil {
		return fmt.Errorf("load: %w", err)
	}
	if e.JSON {
		return cli.EmitJSON(e, map[string]any{ //nolint:wrapcheck // the encoder's prose is the contract
			"loaded": dbPath, "from": dumpPath, "forced": force,
		})
	}
	_, _ = fmt.Fprintln(e.Stdout, "loaded", dbPath, "from", dumpPath)
	return nil
}

// land builds the new database and puts it in place: the discard
// announcement, the atomic rename and the sidecar — everything between a
// parsed dump and a loaded instance.
//
// It carries the writer, and the caller's `exists` verdict on the incumbent,
// solely so the announcement can sit between Build and the rename: §8.3
// asks for the summary to be printed only once nothing can refuse. Build
// never reads, opens or removes the incumbent — it builds into a fresh temp
// file in the same directory — so the counts printed here are the counts
// the top of run would have printed.
func land(
	ctx context.Context, e *cli.Env, dir, dbPath string, text []byte, parsed *Dump, exists bool,
) error {
	built, err := Build(ctx, dir, parsed)
	if err != nil {
		return classifyRefusal(err)
	}
	// Every §8.5 gate has passed and the only step left is the rename that
	// performs the discard, so the announcement is true when it is made.
	if exists {
		if err := printDiscardSummary(ctx, e, dbPath); err != nil {
			_ = os.Remove(built)

			return err
		}
	}
	// Atomic rename: an interrupted load never lands (§8.3). Both paths
	// are fixed .selftracked names, not user input.
	if err := os.Rename(built, dbPath); err != nil {
		_ = os.Remove(built)

		return fmt.Errorf("load: rename: %w", err)
	}
	// The database file is replaced on every load, so §6.1's `wrote_file`
	// is set here; `wrote_row` is the converter's alone, set only when it
	// commits a pending gate-skip marker's row.
	telemetry.PublishWroteFile()
	// The sidecar records the dump these bytes came from (§8.4's writer
	// list names load) — the derived writer's sidecar-only combination,
	// because load hashes the tracked bytes it loaded, not a fresh
	// serialization of the database it just built.
	sidecarWriter := derived.New(dir, derived.Options{
		Wrap: func(_ derived.Stage, err error) error { return fmt.Errorf("load: %w", err) },
	})
	if err := sidecarWriter.Sidecar(text); err != nil {
		return err //nolint:wrapcheck // the writer's Wrap option applied this site's prose already
	}
	return nil
}

// readTrackedDump reads the tracked dump, or gives §6.1's resolution
// refusal when there is none to load.
func readTrackedDump(dumpPath string) ([]byte, error) {
	//nolint:gosec // the fixed tracked-dump path inside .selftracked, not user input
	text, err := os.ReadFile(dumpPath)
	if err != nil {
		const refusal = 1

		return nil, &cli.CodedError{Code: "not-found", Message: noDumpMessage(dumpPath), Status: refusal}
	}

	return text, nil
}

// refuseUnforcedReplace is §8.3's floor: `load --force` is the ONLY
// operation that discards local DB state, so a `load` meeting an existing
// database without the flag refuses instead. The §8.4 divergence matrix
// lives in the write pipeline; this is only the discard floor.
func refuseUnforcedReplace(dbPath string, exists, force bool) error {
	if !exists || force {
		return nil
	}
	const refusal = 1

	return &cli.CodedError{
		Code:    "exists",
		Message: dbPath + " exists; load --force replaces the local database with the tracked dump",
		Status:  refusal,
	}
}

// parseAndMigrate parses the tracked dump and, for an old version, runs
// §8.6's dump-side hydration source: the dump parsed with its own grammar
// migrates through the same transform chain the live-DB path runs, and
// builds at the current version. The tracked dump file is deliberately
// NOT rewritten here — load's sidecar records the bytes it loaded, which
// leaves exactly the §8.4 branch-(5) state, and the next gated verb
// re-dumps.
func parseAndMigrate(e *cli.Env, text []byte) (*Dump, error) {
	parsed, err := Parse(text)
	if err != nil {
		return nil, classifyRefusal(err)
	}
	if parsed.Version >= current {
		return parsed, nil
	}
	// §8.5 step 4 (b)/(c) is keyed by the dump's OWN declared version, and
	// the build below sees only the MIGRATED dump, whose version — and
	// therefore whose closed key set — is the destination's. Checking here
	// as well is what keeps an old dump judged by the set its own version
	// admitted: a v1 dump carrying an `adopt.*` row is refused exactly as it
	// was before v2 existed, instead of being laundered lawful by transit.
	if err := validateMeta(parsed); err != nil {
		return nil, classifyRefusal(err)
	}
	from := parsed.Version
	parsed, err = MigrateCorpus(CorpusFromDump(parsed), from, current, dump.TableOrder())
	if err != nil {
		return nil, classifyRefusal(err)
	}
	_, _ = fmt.Fprintf(e.Stderr, "strk: schema migrated v%d→v%d\n", from, current)
	return parsed, nil
}

// classifyRefusal maps parser/build refusals to the §6.1 contract: a
// refused dump is exit 2 (§8.5 names the exit explicitly — untrusted
// input that failed the boundary is an environment problem, not a clean
// domain refusal).
func classifyRefusal(err error) error {
	if errors.Is(err, ErrRefused) {
		const infra = 2
		return &cli.CodedError{Code: "refused", Message: err.Error(), Status: infra}
	}
	return err
}

func printDiscardSummary(ctx context.Context, e *cli.Env, dbPath string) error {
	db, err := schema.OpenRead(dbPath)
	if err != nil {
		// The file exists but does not open: nothing meaningful to
		// summarize, and --force is exactly for replacing wreckage.
		_, _ = fmt.Fprintln(e.Stderr, "replacing an unreadable local database")
		return nil
	}
	defer func() { _ = db.Close() }()
	var tasks, epics, events int64
	for _, q := range []struct {
		dst   *int64
		query string
	}{
		{&tasks, `SELECT COUNT(*) FROM tasks`},
		{&epics, `SELECT COUNT(*) FROM epics`},
		{&events, `SELECT COUNT(*) FROM events`},
	} {
		if err := db.QueryRowContext(ctx, q.query).Scan(q.dst); err != nil {
			_, _ = fmt.Fprintln(e.Stderr, "replacing a local database that resists inspection")
			return nil
		}
	}
	_, _ = fmt.Fprintf(e.Stderr, "discarding local database: %d task(s), %d epic(s), %d event(s)\n",
		tasks, epics, events)
	return nil
}
