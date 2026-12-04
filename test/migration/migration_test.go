// Package migration_test is §16's golden old-dump migration corpus, which
// activates at schema version 2 (§8.6; amendment
// `verify-gains-an-install-partition-and-the-schema-moves-to-2`).
//
// The corpus is TRACKED ARTEFACTS, not a described obligation. Per historical
// version it carries two frozen files — the old dump, and the byte-exact dump
// the migration is expected to produce — plus, once, a header-only dump one
// version past the binary for the forward-only refusal leg. Freezing the
// EXPECTED OUTPUT as well as the input is what makes the byte-determinism
// claim checkable rather than self-referential: a test that re-serializes and
// compares against its own re-serialization asserts nothing.
//
// A frozen dump is a fossil. `testdata/v1/old.sql` carries DDL(1) byte for
// byte and the five-key schema-v1 `meta`; it is never regenerated, because
// regenerating it would replace the historical artefact with a rendering of
// today's code, which is the one thing the corpus exists to prevent.
//
// The expected file is named for the binary's version, `expected-v<N>.sql`:
// when the version moves, every historical version gains the file for the
// new N, produced once by the new chain and reviewed by hand, and the
// superseded one stays as the fossil of the step it froze. `v2/old.sql` is
// `v1/expected-v2.sql` plus the story rows T_2 has to carry (a story with
// both `consumes` and `produces`, one with `produces` alone beside a
// non-empty `dod`, one with neither), re-stamped with its body digest.
// `v3/old.sql` is `v2/expected-v3.sql` byte for byte: T_3 adds one `meta`
// row and needs no row of its own to carry.
package migration_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// corpusVersions is the corpus's own enumeration of historical versions. It
// is a list rather than a directory walk so that a version whose files were
// deleted fails here instead of shortening the run silently.
var corpusVersions = []int{1, 2, 3}

const (
	instanceDir = ".selftracked"
	dumpFile    = "dump.sql"
)

// TestGoldenCorpusMigratesToTheFrozenExpectedDump is the corpus's primary
// leg (TC-MIG-12): per historical version, the old dump loads under its own
// grammar, migrates, passes full `verify`, and re-serializes BYTE-EQUAL to
// the frozen expected dump.
func TestGoldenCorpusMigratesToTheFrozenExpectedDump(t *testing.T) {
	for _, version := range corpusVersions {
		t.Run(versionName(version), func(t *testing.T) {
			old, expected := corpusPair(t, version)

			// The old dump parses under ITS OWN grammar — the registered
			// historical DDL and column lists — which is the half a "load it
			// and see" test cannot distinguish from the current grammar.
			parsed, err := load.Parse([]byte(old))
			require.NoError(t, err, "the frozen v%d dump must parse under its own grammar", version)
			require.Equal(t, version, parsed.Version, "the frozen dump declares the wrong version")

			i := scratch.New(t)
			i.Init()
			trackedDump := filepath.Join(instanceDir, dumpFile)
			require.NoError(t, os.WriteFile(trackedDump, []byte(old), 0o600))

			res := i.MustRun("load", "--force")
			require.Contains(t, res.Stderr,
				fmt.Sprintf("built the database at schema v%d from the v%d tracked dump", schema.Version, version),
				"load did not report the build")

			// Re-serialize through the shipped verb that owns it — only
			// `migrate` rewrites the dump for a schema (amendment
			// a-schema-bump-is-an-explicit-act) — then compare to the frozen
			// expectation byte for byte.
			res = i.MustRun("migrate")
			require.Contains(t, res.Stdout, fmt.Sprintf("re-dumped: schema v%d", schema.Version))
			got, err := os.ReadFile(trackedDump)
			require.NoError(t, err)
			require.Equal(t, expected, string(got),
				"the migrated dump is not byte-equal to the frozen expected v%d output", schema.Version)

			// `load` leaves STATE.md as it found it (§8.4 branch (5)); the
			// projection is refreshed by its own verb, and R1 check 3 reads
			// it. Refreshing it here keeps the verify leg about the
			// migration rather than about a file the migration never wrote.
			i.MustRun("state")
			// The frozen corpora carry the roots the scaffold of their day
			// seeded at the repository root; init seeds its roots under the
			// instance now (§9 stage 4), so the corpus's roots are created
			// here for R2, which judges the dictionary the dump carries.
			for _, root := range []string{"docs/research", "docs/decisions", "work", "work/runs", "work/reports"} {
				i.Mkdir(root)
			}
			i.MustRun("verify")

			// Byte-determinism: a second serialization of the same database
			// is the same bytes.
			i.MustRun("dump")
			again, err := os.ReadFile(trackedDump)
			require.NoError(t, err)
			require.Equal(t, string(got), string(again), "the re-dump is not byte-deterministic")
		})
	}
}

// TestTransformLandsTheAdoptRowsInKeyOrder is TC-MIG-13 and, for T_3's
// `tracker_branch` row landing after `schema_version`, TC-MIG-17; it exists for
// one row of the design: §8.6 requires transforms to emit rows in serializer
// PK order, the serializer orders `meta` by `key`, and `adopt.binary_channel`
// sorts BEFORE `events_archived_through` — so a naive append lands six rows
// in the wrong position. `meta` carries no INSERT-firing gate, so a naive
// append does not abort the rebuild: it produces a database whose next dump
// differs from the golden one for a reason no gate would explain.
func TestTransformLandsTheAdoptRowsInKeyOrder(t *testing.T) {
	t.Parallel()

	old, _ := corpusPair(t, 1)
	parsed, err := load.Parse([]byte(old))
	require.NoError(t, err)

	migrated, err := load.MigrateCorpus(load.CorpusFromDump(parsed), 1, schema.Version, dump.TableOrder())
	require.NoError(t, err)

	var keys []string
	for _, ins := range migrated.Inserts {
		if ins.Table != "meta" {
			continue
		}
		key, ok := ins.Values[0].(string)
		require.True(t, ok, "a meta key is not text")
		keys = append(keys, key)
	}
	require.Equal(t, []string{
		"adopt.binary_channel", "adopt.gitignore", "adopt.hooks_mode",
		"adopt.instruction_host", "adopt.session_delivery", "adopt.sql_denial",
		"events_archived_through", "idle_days", "prime_cap", "production_globs", "schema_version",
		"tracker_branch",
	}, keys, "T_1 did not re-sort meta into the serializer's key order")
}

// TestMigrationCommutesAcrossTheCorpus is TC-MIG-14: §8.6's commutativity
// claim over the corpus rather than over a synthetic chain — migrating via
// the live database and via the dump must reach the same bytes, asserted at
// `events_archived_through = 0`, the only v0 state (D7 revisits).
func TestMigrationCommutesAcrossTheCorpus(t *testing.T) {
	for _, version := range corpusVersions {
		t.Run(versionName(version), func(t *testing.T) {
			migrationCommutes(t, version)
		})
	}
}

func migrationCommutes(t *testing.T, version int) {
	t.Helper()
	old, expected := corpusPair(t, version)

	// Source A: the dump, through the parse → chain → build engine the load
	// door runs.
	parsed, err := load.Parse([]byte(old))
	require.NoError(t, err)
	viaDump := buildAndSerialize(t, mustMigrate(t, load.CorpusFromDump(parsed), version))

	// Source B: the same state hydrated from a LIVE database standing at the
	// OLD version — DDL(1) plus the frozen rows, no transform run — which is
	// the gate's own source. The transform under test therefore runs once per
	// source, on two independently materialized corpora, and a regression in
	// it can separate them (see buildOldDatabase on why that is not free).
	//
	// The dump is parsed a SECOND time for this leg rather than reusing
	// `parsed`: CorpusFromDump regroups the parsed dump's row slices without
	// copying them, so the chain above — pinSchemaVersion writes into the
	// `meta` row in place — has already edited `parsed`'s own rows. Sharing
	// them would seed the live database from a half-migrated corpus.
	reparsed, err := load.Parse([]byte(old))
	require.NoError(t, err)
	oldDB := buildOldDatabase(t, reparsed, version)
	hydrated, err := load.HydrateCorpus(t.Context(), oldDB, load.Steps[version].Tables)
	require.NoError(t, err)
	viaDB := buildAndSerialize(t, mustMigrate(t, hydrated, version))

	require.Equal(t, viaDump, viaDB, "the migration does not commute across its two sources")
	require.Equal(t, expected, viaDump, "neither source reproduces the frozen expected dump")
}

// TestOneVersionPastTheBinaryIsRefused is TC-MIG-15: the corpus's refusal
// leg. A header-only dump declaring one version past this binary is refused
// forward-only, before any data is read — the parser resolves the version
// first, so the absent DDL block never gets a say.
func TestOneVersionPastTheBinaryIsRefused(t *testing.T) {
	t.Parallel()

	text := readCorpusFile(t, filepath.Join("testdata", "needs-newer-binary.sql"))
	_, err := load.Parse([]byte(text))
	require.ErrorIs(t, err, load.ErrRefused)
	require.Contains(t, err.Error(), "requires a newer binary")
}

// mustMigrate runs the chain from a corpus version to this binary's.
func mustMigrate(t *testing.T, c *load.Corpus, from int) *load.Dump {
	t.Helper()
	d, err := load.MigrateCorpus(c, from, schema.Version, dump.TableOrder())
	require.NoError(t, err)

	return d
}

// buildAndSerialize runs a migrated dump through the real §8.5 build — every
// schema gate and the DB-only §7 rules live — and serializes the result.
func buildAndSerialize(t *testing.T, d *load.Dump) string {
	t.Helper()
	path, err := load.Build(context.Background(), t.TempDir(), d)
	require.NoError(t, err)
	db, err := schema.OpenRead(path)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	out, err := dump.Serialize(context.Background(), db)
	require.NoError(t, err)

	return string(out)
}

// buildOldDatabase materializes the frozen old dump as a database at ITS OWN
// version — §8.6's live-DB hydration source — WITHOUT running a transform
// on the way there.
//
// The non-circularity is the whole construction, and it is stated because an
// earlier version of this helper did not have it: it migrated the corpus
// first and built the RESULT, so the "live database at its own version" was
// already at the current version, the migration the caller then ran was a
// no-op (transformV1 skips keys already present), and both sides of the
// commutation assertion descended from one transformed corpus — a comparison
// no transform regression could separate.
//
// Here the database is created from the version's FROZEN DDL
// (internal/load/ddl_v<k>.sql, reached as `load.Steps[k].DDL`) and the
// frozen dump's own rows are inserted verbatim through that version's own
// column lists. Nothing in this function knows what a transform does; the migration
// under test runs exactly once, in the caller, on the corpus hydrated from
// this database.
func buildOldDatabase(t *testing.T, parsed *load.Dump, oldest int) *sql.DB {
	t.Helper()
	step, registered := load.Steps[oldest]
	require.True(t, registered, "schema v%d carries no registered Step", oldest)
	columns := make(map[string]string, len(step.Tables))
	for _, spec := range step.Tables {
		columns[spec.Name] = spec.Columns
	}

	db, err := schema.OpenLoadBuild(filepath.Join(t.TempDir(), "old.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.ExecContext(t.Context(), step.DDL)
	require.NoError(t, err, "DDL(%d) must apply as it stood", oldest)

	// The parsed dump's inserts are already in the serializer's FK-safe
	// table order, so replaying them in order needs no second opinion about
	// parents and children.
	for _, ins := range parsed.Inserts {
		cols, known := columns[ins.Table]
		require.True(t, known, "table %q is outside schema v%d's whitelist", ins.Table, oldest)
		args := make([]any, len(ins.Values))
		for i, v := range ins.Values {
			args[i] = v
		}
		params := strings.TrimSuffix(strings.Repeat("?, ", len(args)), ", ")
		q := "INSERT INTO " + ins.Table + " (" + cols + ") VALUES (" + params + ")"
		_, err = db.ExecContext(t.Context(), q, args...)
		require.NoError(t, err, "a frozen v%d row for %s must land in a v%d database", oldest, ins.Table, oldest)
	}
	requireDatabaseIsAtTheOldVersion(t, db, oldest)

	return db
}

// requireDatabaseIsAtTheOldVersion keeps the live-DB leg honest against a
// future edit: the database hydration reads must still be the OLD version —
// its `schema_version` row unmoved and none of what that version's transform
// introduces present: T_1's `adopt.*` rows, T_2's `story_artifacts` table,
// T_3's `tracker_branch` row.
// Without this guard the leg could quietly go back to hydrating an
// already-migrated database, and the commutation assertion would go back to
// comparing a corpus with itself.
func requireDatabaseIsAtTheOldVersion(t *testing.T, db *sql.DB, version int) {
	t.Helper()
	var stamped string
	require.NoError(t, db.QueryRowContext(t.Context(),
		`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&stamped))
	require.Equal(t, strconv.Itoa(version), stamped, "the live-DB source is not at the old version")
	probe := map[int]string{
		1: `SELECT count(*) FROM meta WHERE key LIKE 'adopt.%'`,
		2: `SELECT count(*) FROM sqlite_schema WHERE name = 'story_artifacts'`,
		3: `SELECT count(*) FROM meta WHERE key = 'tracker_branch'`,
	}[version]
	require.NotEmpty(t, probe, "schema v%d has no old-version probe; add one beside its corpus", version)
	var n int
	require.NoError(t, db.QueryRowContext(t.Context(), probe).Scan(&n))
	require.Zero(t, n, "the live-DB source already carries what T_%d is supposed to add", version)
}

// corpusPair reads one version's two frozen files.
func corpusPair(t *testing.T, version int) (string, string) {
	t.Helper()
	dir := filepath.Join("testdata", versionName(version))

	return readCorpusFile(t, filepath.Join(dir, "old.sql")),
		readCorpusFile(t, filepath.Join(dir, "expected-"+versionName(schema.Version)+".sql"))
}

// readCorpusFile reads a frozen corpus file, failing loudly when it is
// missing: a corpus that silently shrank is a corpus that proves less than it
// claims.
func readCorpusFile(t *testing.T, rel string) string {
	t.Helper()
	// scratch.New chdirs the test into a temp directory, so the corpus is
	// resolved against the package directory captured before that happens.
	b, err := os.ReadFile(filepath.Join(packageDir, rel))
	require.NoError(t, err, "the golden corpus file %s is missing", rel)

	return string(b)
}

// versionName is a version's directory name in the corpus.
func versionName(version int) string {
	return "v" + strconv.Itoa(version)
}

// packageDir is this package's own directory, captured at init: scratch.New
// chdirs the test into a temp directory, so a corpus path resolved relatively
// after that point would look for the fixtures inside the scratch tracker.
var packageDir = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}

	return filepath.Dir(file)
}()

// TestFreshCloneOfAnOlderDumpIsMigratedExplicitly is the fresh-clone leg
// (amendments schema-migration-is-honest-and-self-describing and
// a-schema-bump-is-an-explicit-act): `load` of the frozen v2 dump builds the
// database and says the dump is still v2; the next `prime`, meeting the
// database ahead of the tracked dump, is refused needs-migration with a
// message naming both causes and no crash, the dump untouched; `migrate`
// re-dumps it. A clone that runs `migrate` first builds and re-dumps in one
// step.
func TestFreshCloneOfAnOlderDumpIsMigratedExplicitly(t *testing.T) {
	old, _ := corpusPair(t, 2)
	i := scratch.New(t)
	i.Init()
	trackedDump := filepath.Join(instanceDir, dumpFile)
	dbPath := filepath.Join(instanceDir, "db.sqlite")
	require.NoError(t, os.WriteFile(trackedDump, []byte(old), 0o600))
	// A clone carries the tracked pair and no database.
	require.NoError(t, os.Remove(dbPath))

	res := i.MustRun("load")
	require.Contains(t, res.Stderr,
		fmt.Sprintf("built the database at schema v%d from the v2 tracked dump", schema.Version))

	res = i.Run("prime")
	require.Equal(t, 2, res.Code, "prime over an unmigrated dump must refuse: %s", res.Stderr)
	require.Contains(t, res.Stderr, `"needs-migration"`)
	require.Contains(t, res.Stderr, "a load of an older dump or a migration cut before its re-dump")
	require.Contains(t, res.Stderr, "every teammate needs this strk or newer to commit")
	require.NotContains(t, res.Stderr, "crash residue")
	got, err := os.ReadFile(trackedDump)
	require.NoError(t, err)
	require.Equal(t, old, string(got), "a refused prime rewrote the tracked dump")

	res = i.MustRun("migrate")
	require.Contains(t, res.Stderr, fmt.Sprintf("strk: schema v%d re-dump completed", schema.Version))
	requireHeaderAt(t, trackedDump, schema.Version)
	i.MustRun("prime")

	// The one-step clone: no database, `migrate` straight away.
	require.NoError(t, os.WriteFile(trackedDump, []byte(old), 0o600))
	require.NoError(t, os.Remove(dbPath))
	res = i.MustRun("migrate")
	require.Contains(t, res.Stdout, fmt.Sprintf("migrated: schema v2→v%d", schema.Version))
	require.NotContains(t, res.Stderr, "strk migrate re-dumps", "migrate must not print load's line naming itself")
	requireHeaderAt(t, trackedDump, schema.Version)
}

// TestLoadOfAnOlderDumpKeepsThePendingSkipMarker: converting the marker
// re-dumps, and only `migrate` may rewrite the tracked dump for a schema
// (§8.6), so a load of an older dump leaves both as they are; the next write
// verb converts the marker.
func TestLoadOfAnOlderDumpKeepsThePendingSkipMarker(t *testing.T) {
	old, _ := corpusPair(t, 3)
	i := scratch.New(t)
	i.Init()
	trackedDump := filepath.Join(instanceDir, dumpFile)
	marker := filepath.Join(instanceDir, "skip-pending")
	require.NoError(t, os.WriteFile(trackedDump, []byte(old), 0o600))
	i.MustRun("gate", "skip-mark")

	i.MustRun("load", "--force")
	got, err := os.ReadFile(trackedDump)
	require.NoError(t, err)
	require.Equal(t, old, string(got), "load rewrote the older tracked dump")
	require.FileExists(t, marker, "load dropped the pending marker")

	i.MustRun("migrate")
	i.MustRun("create", "--title", "the next write")
	require.NoFileExists(t, marker, "the next write left the marker pending")
}

// TestLoadForceCountsWhatAnOlderLocalDatabaseHolds: the discard count
// compares rows of one schema version, so an older local database is
// migrated before it is counted — one marked by an interrupted migration
// included, whose user_version is negated.
func TestLoadForceCountsWhatAnOlderLocalDatabaseHolds(t *testing.T) {
	for _, version := range corpusVersions {
		t.Run(versionName(version), func(t *testing.T) {
			old, _ := corpusPair(t, version)
			parsed, err := load.Parse([]byte(old))
			require.NoError(t, err)
			local := buildOldDatabase(t, parsed, version)

			i := scratch.New(t)
			i.Init()
			dbPath := filepath.Join(i.Dir, instanceDir, "db.sqlite")
			require.NoError(t, os.WriteFile(filepath.Join(instanceDir, dumpFile), []byte(old), 0o600))
			// place makes local the instance's database, at userVersion.
			place := func(userVersion int) {
				require.NoError(t, os.Remove(dbPath))
				_, err := local.ExecContext(t.Context(), fmt.Sprintf(
					"PRAGMA application_id = %d; PRAGMA user_version = %d;", schema.ApplicationID, userVersion))
				require.NoError(t, err)
				_, err = local.ExecContext(t.Context(), `VACUUM INTO ?`, dbPath)
				require.NoError(t, err)
			}

			place(version)
			res := i.MustRun("load", "--force")
			require.Contains(t, res.Stderr, "discarding nothing the tracked dump lacks")

			_, err = local.ExecContext(t.Context(), `UPDATE tasks SET title = 'changed here' WHERE id = 1`)
			require.NoError(t, err)
			place(-version)
			res = i.MustRun("load", "--force")
			require.Contains(t, res.Stderr,
				"discarding 1 local row(s) the tracked dump lacks or holds differently: tasks 1\n")

			left, err := filepath.Glob(dbPath + ".*")
			require.NoError(t, err)
			require.Empty(t, left, "a temporary database was left behind")
		})
	}
}

// TestMigrateOfAPopulatedOlderDatabase runs the live-database migration whole
// — the lock, the hydration, the real transform chain, the swap and the
// re-dump — over each frozen corpus, and follows the repair each refusal on
// the way names: `migrate` for an older database, `load --force` for one an
// interrupted migration left marked.
func TestMigrateOfAPopulatedOlderDatabase(t *testing.T) {
	for _, version := range corpusVersions {
		t.Run(versionName(version), func(t *testing.T) {
			old, expected := corpusPair(t, version)
			parsed, err := load.Parse([]byte(old))
			require.NoError(t, err)
			local := buildOldDatabase(t, parsed, version)

			i := scratch.New(t)
			i.Init()
			trackedDump := filepath.Join(instanceDir, dumpFile)
			dbPath := filepath.Join(i.Dir, instanceDir, "db.sqlite")
			// place makes the instance the older tracker: its dump, the sidecar
			// of that dump, and its database at userVersion.
			place := func(userVersion int) {
				require.NoError(t, os.WriteFile(trackedDump, []byte(old), 0o600))
				require.NoError(t, dump.WriteSidecar(instanceDir, []byte(old)))
				require.NoError(t, os.Remove(dbPath))
				_, err := local.ExecContext(t.Context(), fmt.Sprintf(
					"PRAGMA application_id = %d; PRAGMA user_version = %d;", schema.ApplicationID, userVersion))
				require.NoError(t, err)
				_, err = local.ExecContext(t.Context(), `VACUUM INTO ?`, dbPath)
				require.NoError(t, err)
			}
			// migrated runs migrate and holds its dump to the frozen one.
			migrated := func(line string) {
				require.Contains(t, i.MustRun("migrate").Stdout, line)
				got, err := os.ReadFile(trackedDump)
				require.NoError(t, err)
				require.Equal(t, expected, string(got), "the migrated dump is not the frozen expected one")
			}

			place(version)
			res := i.Run("prime")
			require.Equal(t, 2, res.Code, "prime over an older database must refuse: %s", res.Stderr)
			require.Contains(t, res.Stderr, `"needs-migration"`)
			require.Contains(t, res.Stderr, `"hint":"strk migrate"`)
			migrated(fmt.Sprintf("migrated: schema v%d→v%d", version, schema.Version))
			i.MustRun("prime")

			place(-version)
			res = i.Run("prime")
			require.Equal(t, 2, res.Code, "prime over a marked database must refuse: %s", res.Stderr)
			require.Contains(t, res.Stderr, `"migration-interrupted"`)
			require.Contains(t, res.Stderr, "strk load --force rebuilds from the tracked dump")
			i.MustRun("load", "--force")
			migrated(fmt.Sprintf("re-dumped: schema v%d", schema.Version))
			i.MustRun("create", "--title", "after the recovery")
		})
	}
}

// requireHeaderAt asserts the tracked dump's header names version v.
func requireHeaderAt(t *testing.T, path string, v int) {
	t.Helper()
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(string(got), fmt.Sprintf("-- selftracked dump schema_version=%d ", v)),
		"the re-dump did not land: %q", strings.SplitN(string(got), "\n", 2)[0])
}
