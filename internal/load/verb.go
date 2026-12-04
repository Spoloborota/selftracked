package load

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	sqlite "modernc.org/sqlite"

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
	parsed, dumpVersion, err := parseAndMigrate(text)
	if err != nil {
		return err
	}
	if err := land(ctx, e, dir, dbPath, text, parsed, exists); err != nil {
		return err
	}
	if dumpVersion < current {
		// The database is built at the current version and the tracked dump
		// stays as committed: only `migrate` rewrites it, and every other verb
		// refuses the state this leaves until it has (amendment
		// a-schema-bump-is-an-explicit-act). Printed only now, when the
		// database it speaks of is in place.
		_, _ = fmt.Fprintf(e.Stderr,
			"strk: built the database at schema v%d from the v%d tracked dump — strk migrate re-dumps the dump at v%d\n",
			current, dumpVersion, current)
	}
	// A gate skip recorded before this load (§6.2) is converted now: load
	// is "what runs after a divergence", and INV-277 names it as the marker
	// converter alongside the next write verb. The conversion re-dumps, so
	// the freshly loaded state gains one local unsynced event — exactly the
	// skip that had not yet reached the tracked history. That re-dump is
	// also why a load of an OLDER dump leaves the marker pending: it would
	// rewrite the tracked dump at the current schema, which only `migrate`
	// may do (§8.6), so the next write verb, the other converter, converts
	// it. The converter is handed in by the composition root: the marker's
	// own unit is internal/skipmarker, but the conversion writes an events
	// row through the write pipeline, which lives in internal/verb — a
	// package the loader must not depend on (it is what `load` rebuilds for).
	if dumpVersion == current {
		if err := convert(ctx); err != nil {
			return fmt.Errorf("load: %w", err)
		}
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
		if err := printDiscardSummary(ctx, e, dbPath, built); err != nil {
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

// maxDumpBytes bounds what ReadDumpFile reads: 256 MiB.
const maxDumpBytes = 256 << 20

// errDumpTooLarge is the refusal of a file past that bound.
var errDumpTooLarge = fmt.Errorf("%w: the file is larger than 256 MiB, which no tracked dump is", ErrRefused)

// ReadDumpFile reads a tracked dump whole, refusing one past maxDumpBytes:
// the file may arrive with a pull, and memory must not scale with what it
// claims to be. A regular file is refused by its size, unread; any other
// kind, which reports no size, is read up to the bound.
func ReadDumpFile(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // the fixed tracked-dump path inside .selftracked, not user input
	if err != nil {
		return nil, fmt.Errorf("open the tracked dump: %w", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat the tracked dump: %w", err)
	}
	if info.Mode().IsRegular() && info.Size() > maxDumpBytes {
		return nil, errDumpTooLarge
	}
	text, err := io.ReadAll(io.LimitReader(f, maxDumpBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read the tracked dump: %w", err)
	}
	if len(text) > maxDumpBytes {
		return nil, errDumpTooLarge
	}
	return text, nil
}

// readTrackedDump reads the tracked dump, or gives §6.1's resolution
// refusal when there is none to load, or §8.5's when the file is too large
// to be one.
func readTrackedDump(dumpPath string) ([]byte, error) {
	text, err := ReadDumpFile(dumpPath)
	if errors.Is(err, ErrRefused) {
		return nil, classifyRefusal(err)
	}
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
// leaves exactly the §8.4 branch-(5) state, which every verb but
// `migrate` refuses until `migrate` re-dumps. The second result is the
// version the tracked dump itself declares.
func parseAndMigrate(text []byte) (*Dump, int, error) {
	parsed, err := Parse(text)
	if err != nil {
		return nil, 0, classifyRefusal(err)
	}
	from := parsed.Version
	if from >= current {
		return parsed, from, nil
	}
	// §8.5 step 4 is keyed by the dump's OWN declared version, and the build
	// below sees only the MIGRATED dump, whose version — and therefore whose
	// schema_version row and closed key set — is the destination's. Checking
	// here as well is what keeps an old dump judged by its own version: one
	// whose schema_version row is missing or wrong is refused before the
	// migration pins that row, and a v1 dump carrying an `adopt.*` row is
	// refused exactly as it was before v2 existed, instead of being
	// laundered lawful by transit.
	if err := requireOwnMetaRows(parsed); err != nil {
		return nil, 0, classifyRefusal(err)
	}
	if err := validateMeta(parsed); err != nil {
		return nil, 0, classifyRefusal(err)
	}
	parsed, err = MigrateCorpus(CorpusFromDump(parsed), from, current, dump.TableOrder())
	if err != nil {
		return nil, 0, classifyRefusal(err)
	}
	return parsed, from, nil
}

// BuildFromTracked is `migrate`'s source where there is no database: the
// tracked dump built into a fresh database exactly as `load` builds it,
// sidecar included, so the gate then finds §8.4's branch-(5) state and
// re-dumps (amendment a-schema-bump-is-an-explicit-act). It refuses as
// `load` does when there is no dump to build from.
func BuildFromTracked(e *cli.Env) error {
	dir := instanceDir
	text, err := readTrackedDump(filepath.Join(dir, dumpFile))
	if err != nil {
		return err
	}
	parsed, _, err := parseAndMigrate(text)
	if err != nil {
		return err
	}
	return land(context.Background(), e, dir, filepath.Join(dir, dbFile), text, parsed, false)
}

// errNeedsNewerBinary marks the refusal of a dump newer than this binary,
// whose text it carries.
var errNeedsNewerBinary = errors.New("requires a newer binary")

// restoreClause names the repair for a damaged tracked dump, which is git's
// and not a verb's: the same clause `init`'s clone refusal carries, so the
// two doors a user with an unusable dump meets name one way out (task
// #454). Where the file is not tracked, the command fails and changes
// nothing.
const restoreClause = "; if the tracked dump was damaged, git checkout HEAD -- " + instance.DirName + "/" + dumpFile +
	" restores its committed version (uncommitted edits to it are lost)" +
	"; if the committed version is refused too, the commit that brought it has to be corrected where it was made"

// classifyRefusal maps parser/build refusals to the §6.1 contract: a
// refused dump is exit 2 (§8.5 names the exit explicitly — untrusted
// input that failed the boundary is an environment problem, not a clean
// domain refusal).
func classifyRefusal(err error) error {
	if errors.Is(err, ErrRefused) {
		const infra = 2
		msg := err.Error()
		if !errors.Is(err, errNeedsNewerBinary) {
			// A newer dump is no damage: its repair is an upgrade, which
			// the message already names.
			msg += restoreClause
		}
		return &cli.CodedError{Code: "refused", Message: msg, Status: infra}
	}
	return err
}

// printDiscardSummary announces what `load --force` discards: the rows of
// the local database that the database about to replace it does not hold
// as they stand, counted per table (amendment
// `divergence-recovery-says-what-it-reverts`, §8.3). Totals said nothing
// about which way to choose; the delta is what exists nowhere else. Both
// sides are compared as their dump serializations — one line per row, the
// same writer for both — so a row changed locally counts as one the
// tracked dump lacks. A locked database is no wreckage: its rows cannot be
// counted now, so the load is refused instead of replacing it uncounted.
func printDiscardSummary(ctx context.Context, e *cli.Env, dbPath, built string) error {
	db, err := schema.OpenRead(dbPath)
	if err != nil {
		// The file exists but does not open: nothing meaningful to
		// summarize, and --force is exactly for replacing wreckage.
		_, _ = fmt.Fprintln(e.Stderr, "replacing an unreadable local database")
		return nil //nolint:nilerr // wreckage is announced, not refused: --force exists to replace it
	}
	local, err := serializeLocal(ctx, db, filepath.Dir(dbPath))
	_ = db.Close()
	if IsBusy(err) {
		const infra = 2

		return &cli.CodedError{
			Code: "busy",
			Message: "the database is locked by another process, so what load --force would discard " +
				"cannot be counted — retry when it has finished",
			Status: infra,
		}
	}
	if err != nil {
		_, _ = fmt.Fprintln(e.Stderr, "replacing a local database that resists inspection")
		return nil //nolint:nilerr // as above
	}
	incoming, err := serializeAt(ctx, built)
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	_, _ = fmt.Fprintln(e.Stderr, discardLine(rowsOnlyIn(local, incoming)))
	return nil
}

// IsBusy reports whether err is SQLite's refusal of a database another
// connection holds locked.
func IsBusy(err error) bool {
	const primaryMask, busy, locked = 0xff, 5, 6
	if se, ok := errors.AsType[*sqlite.Error](err); ok {
		c := se.Code() & primaryMask
		return c == busy || c == locked
	}
	return false
}

// serializeLocal is the local database's dump serialization at the current
// schema version. An older database is migrated into a temporary one in dir
// and serialized from there, so the count compares rows of one version; the
// local file itself is only read.
func serializeLocal(ctx context.Context, db *sql.DB, dir string) ([]byte, error) {
	tx, err := schema.BeginRead(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("read the local database: %w", err)
	}
	text, migrated, err := readLocal(ctx, tx)
	// The read pass is over, so the SHARED lock goes back before the build.
	_ = tx.Rollback()
	if err != nil || migrated == nil {
		return text, err
	}
	path, err := Build(ctx, dir, migrated)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(path) }()

	return serializeAt(ctx, path)
}

// readLocal reads the local database inside the caller's read transaction,
// so the pass sees one instant (§3.1). For an older version Steps holds it
// returns the rows migrated to the current version, for any other the
// serialization. An interrupted migration leaves the version negated, so
// the sign is dropped.
func readLocal(ctx context.Context, tx *sql.Tx) ([]byte, *Dump, error) {
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return nil, nil, fmt.Errorf("read the local user_version: %w", err)
	}
	version = max(version, -version)
	step, known := Steps[version]
	if !known || version >= current {
		text, err := dump.Serialize(ctx, tx)
		if err != nil {
			return nil, nil, fmt.Errorf("read the local database: %w", err)
		}
		return text, nil, nil
	}
	corpus, err := HydrateCorpus(ctx, tx, step.Tables)
	if err != nil {
		return nil, nil, err
	}
	migrated, err := MigrateCorpus(corpus, version, current, dump.TableOrder())
	if err != nil {
		return nil, nil, err
	}
	return nil, migrated, nil
}

// serializeAt is the dump serialization of the database at path, read
// through a read-only connection.
func serializeAt(ctx context.Context, path string) ([]byte, error) {
	db, err := schema.OpenRead(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", filepath.Base(path), err)
	}
	defer func() { _ = db.Close() }()

	text, err := dump.Serialize(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	return text, nil
}

// rowsOnlyIn counts, per table, the row lines of a that b does not hold,
// each line of b matching at most one of a.
func rowsOnlyIn(a, b []byte) map[string]int {
	have := map[string]int{}
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(line, rowPrefix) {
			have[line]++
		}
	}
	only := map[string]int{}
	for line := range strings.SplitSeq(string(a), "\n") {
		if !strings.HasPrefix(line, rowPrefix) {
			continue
		}
		if have[line] > 0 {
			have[line]--

			continue
		}
		table, _, _ := strings.Cut(strings.TrimPrefix(line, rowPrefix), " ")
		only[table]++
	}
	return only
}

// rowPrefix opens every data line of a dump (§8.1).
const rowPrefix = "INSERT INTO "

// discardLine renders the per-table delta in the dump's table order.
func discardLine(only map[string]int) string {
	var parts []string
	total := 0
	for _, t := range dump.TableOrder() {
		if n := only[t]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", t, n))
			total += n
		}
	}
	if total == 0 {
		return "discarding nothing the tracked dump lacks: every local row is in it"
	}
	return fmt.Sprintf("discarding %d local row(s) the tracked dump lacks or holds differently: %s",
		total, strings.Join(parts, ", "))
}
