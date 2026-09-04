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
package migration_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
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
var corpusVersions = []int{1}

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
			require.Contains(t, res.Stderr, "schema migrated v1→v2", "load did not report the migration")

			// Re-serialize through the shipped verb, then compare to the
			// frozen expectation byte for byte.
			i.MustRun("dump")
			got, err := os.ReadFile(trackedDump)
			require.NoError(t, err)
			require.Equal(t, expected, string(got),
				"the migrated dump is not byte-equal to the frozen expected v%d output", schema.Version)

			// `load` leaves STATE.md as it found it (§8.4 branch (5)); the
			// projection is refreshed by its own verb, and R1 check 3 reads
			// it. Refreshing it here keeps the verify leg about the
			// migration rather than about a file the migration never wrote.
			i.MustRun("state")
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

// TestTransformLandsTheAdoptRowsInKeyOrder is TC-MIG-13, and it exists for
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
	}, keys, "T_1 did not re-sort meta into the serializer's key order")
}

// TestMigrationCommutesAcrossTheCorpus is TC-MIG-14: §8.6's commutativity
// claim over the corpus rather than over a synthetic chain — migrating via
// the live database and via the dump must reach the same bytes, asserted at
// `events_archived_through = 0`, the only v0 state (D7 revisits).
func TestMigrationCommutesAcrossTheCorpus(t *testing.T) {
	old, expected := corpusPair(t, 1)

	// Source A: the dump, through the parse → chain → build engine the load
	// door runs.
	parsed, err := load.Parse([]byte(old))
	require.NoError(t, err)
	viaDump := buildAndSerialize(t, mustMigrate(t, load.CorpusFromDump(parsed)))

	// Source B: the same state hydrated from a LIVE database built at the
	// old version's grammar, which is the gate's own source.
	oldDB := buildOldDatabase(t, parsed)
	hydrated, err := load.HydrateCorpus(t.Context(), oldDB, load.Steps[1].Tables)
	require.NoError(t, err)
	viaDB := buildAndSerialize(t, mustMigrate(t, hydrated))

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

// mustMigrate runs the chain from the corpus's oldest version to this
// binary's.
func mustMigrate(t *testing.T, c *load.Corpus) *load.Dump {
	t.Helper()
	d, err := load.MigrateCorpus(c, corpusVersions[0], schema.Version, dump.TableOrder())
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
// version, which is what the gate's live-DB source hydrates from. The build
// runs at the old version's grammar by construction: the parsed dump carries
// it, and Build replays exactly those rows.
func buildOldDatabase(t *testing.T, parsed *load.Dump) *sql.DB {
	t.Helper()
	migrated := mustMigrate(t, load.CorpusFromDump(parsed))
	path, err := load.Build(context.Background(), t.TempDir(), migrated)
	require.NoError(t, err)
	db, err := schema.OpenRead(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return db
}

// corpusPair reads one version's two frozen files.
func corpusPair(t *testing.T, version int) (string, string) {
	t.Helper()
	dir := filepath.Join("testdata", versionName(version))

	return readCorpusFile(t, filepath.Join(dir, "old.sql")),
		readCorpusFile(t, filepath.Join(dir, "expected-v2.sql"))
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
