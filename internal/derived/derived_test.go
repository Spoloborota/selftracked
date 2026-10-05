package derived_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/derived"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
)

const (
	instanceDir = ".selftracked"
	dumpFile    = "dump.sql"
	hashFile    = "dump.hash"
	stateFile   = "STATE.md"
)

// tracker builds a real tracker on disk — a .selftracked directory with a
// real SQLite database carrying a few rows — and returns its root and an
// open handle. Real SQLite, never a stub: the component's whole job is to
// turn a database into three files, and a fake database proves nothing
// about the bytes that land.
func tracker(t *testing.T) (string, *sql.DB) {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, instanceDir), 0o750))
	db, err := schema.Open(filepath.Join(root, instanceDir, "db.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, schema.Create(t.Context(), db))
	_, err = db.ExecContext(t.Context(),
		`INSERT INTO epics (slug, goal, status, created_at) VALUES ('demo', 'ship it', 'ACTIVE', '2026-01-01T00:00:00Z')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(),
		`INSERT INTO tasks (title, status, created_at, updated_at)
		 VALUES ('a task', 'OPEN', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	require.NoError(t, err)
	return root, db
}

func wantDump(t *testing.T, db *sql.DB) []byte {
	t.Helper()
	text, err := dump.Serialize(t.Context(), db)
	require.NoError(t, err)
	return text
}

func wantState(t *testing.T, db *sql.DB) []byte {
	t.Helper()
	text, err := state.Render(t.Context(), db)
	require.NoError(t, err)
	return text
}

// residue lists the staging temp files left under dir — none may survive a
// completed write, successful or failed.
func residue(t *testing.T, dir string) []string {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(dir, "*.tmp-*"))
	require.NoError(t, err)
	return left
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("stat %s: %v", path, err)
	}
	return err == nil
}

// TestAllWritesTheTriad is the component's core contract: one call lands
// the dump, the projection and the sidecar, each byte-equal to its own
// deterministic render, with the sidecar hashing exactly the dump written.
func TestAllWritesTheTriad(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)
	instance := filepath.Join(root, instanceDir)

	require.NoError(t, derived.New(instance, derived.Options{}).All(t.Context(), db))

	dumped, err := os.ReadFile(filepath.Join(instance, dumpFile))
	require.NoError(t, err)
	assert.Equal(t, wantDump(t, db), dumped)

	rendered, err := os.ReadFile(filepath.Join(root, instanceDir, stateFile))
	require.NoError(t, err)
	assert.Equal(t, wantState(t, db), rendered)

	sidecar, err := os.ReadFile(filepath.Join(instance, hashFile))
	require.NoError(t, err)
	sum := sha256.Sum256(dumped)
	assert.Equal(t, hex.EncodeToString(sum[:])+"\n", string(sidecar))
}

// TestAllObservesTheSpecOrder pins §6.1: dump, THEN STATE.md, THEN the
// sidecar. The order is the reason the sidecar can certify the pair.
func TestAllObservesTheSpecOrder(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)

	var seen []derived.Stage
	w := derived.New(filepath.Join(root, instanceDir), derived.Options{
		Observe: func(stage derived.Stage) { seen = append(seen, stage) },
	})
	require.NoError(t, w.All(t.Context(), db))

	assert.Equal(t, []derived.Stage{derived.StageDump, derived.StageState, derived.StageSidecar}, seen)
}

// TestAllStagesEveryWrite: a completed triad leaves no temp file behind,
// in the instance directory or at the root — the staged writes rename,
// they do not accumulate.
func TestAllStagesEveryWrite(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)
	instance := filepath.Join(root, instanceDir)

	w := derived.New(instance, derived.Options{})
	require.NoError(t, w.All(t.Context(), db))
	// Twice: the second pass overwrites files that already exist, which is
	// the rename path a first write never exercises.
	require.NoError(t, w.All(t.Context(), db))

	assert.Empty(t, residue(t, instance))
	assert.Empty(t, residue(t, root))

	info, err := os.Stat(filepath.Join(root, instanceDir, stateFile))
	require.NoError(t, err)
	assert.Equal(t, fs.FileMode(0o644), info.Mode().Perm())
}

// TestStateWriteFailureCleansItsTemp: when the rename cannot land — here a
// directory sits where STATE.md belongs — the staged write reports the
// failure and removes its temp file rather than leaving one behind.
func TestStateWriteFailureCleansItsTemp(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)
	require.NoError(t, os.Mkdir(filepath.Join(root, instanceDir, stateFile), 0o750))

	var stages []derived.Stage
	w := derived.New(filepath.Join(root, instanceDir), derived.Options{
		Wrap: func(stage derived.Stage, err error) error { stages = append(stages, stage); return err },
	})
	err := w.State(t.Context(), db)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "write "+filepath.Join(root, instanceDir, stateFile))
	assert.Equal(t, []derived.Stage{derived.StageState}, stages)
	assert.Empty(t, residue(t, root))
	assert.Empty(t, residue(t, filepath.Join(root, instanceDir)))
}

// TestStateStagesInsideTheInstance pins where STATE.md's staging file is
// created (§9, amendment `the-ignore-file-lives-in-the-instance`): in the
// instance directory, which the instance's ignore file covers, never beside
// STATE.md at the repository root when the layout stage put it there. The
// tracker here carries a generated root STATE.md, which the resolver reads
// (§9 stage 5). With the root made unwritable a new file cannot be created
// there, so a staging file beside the target would fail at creation; staged
// in the instance, the write fails only at the rename, names the target,
// leaves the previous STATE.md byte for byte, and removes its staging file.
//
// That half proves only where the staging file is NOT created. The second
// half proves where it IS: with the root writable again and the instance
// made unwritable, a staging file created anywhere else — the system
// temporary directory included — would be created and renamed into place;
// staged in the instance, the write fails at creation, before any rename,
// and STATE.md keeps its previous bytes.
func TestStateStagesInsideTheInstance(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("directory permissions do not bind the superuser")
	}
	root, db := tracker(t)
	instance := filepath.Join(root, instanceDir)
	w := derived.New(instance, derived.Options{})
	require.NoError(t, w.State(t.Context(), db))
	// The layout stage's alternative: the generated file moved to the root,
	// where the resolver reads it (§9 stage 5).
	require.NoError(t, os.Rename(filepath.Join(instance, stateFile), filepath.Join(root, stateFile)))
	before, err := os.ReadFile(filepath.Join(root, stateFile))
	require.NoError(t, err)

	require.NoError(t, os.Chmod(root, 0o500))
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) })

	err = w.State(t.Context(), db)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rename")
	assert.Contains(t, err.Error(), "write "+filepath.Join(root, stateFile))

	after, err := os.ReadFile(filepath.Join(root, stateFile))
	require.NoError(t, err)
	assert.Equal(t, before, after)
	assert.Empty(t, residue(t, instance))

	// The second half: the bytes are rendered first, so nothing below
	// touches the database inside the unwritable instance.
	require.NoError(t, os.Chmod(root, 0o700))
	text, err := w.RenderState(t.Context(), db)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(instance, 0o500))
	t.Cleanup(func() { _ = os.Chmod(instance, 0o700) })

	err = w.WriteStateText(append(text, "staged outside the instance\n"...))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "rename")
	assert.Contains(t, err.Error(), "write "+filepath.Join(root, stateFile))

	after, err = os.ReadFile(filepath.Join(root, stateFile))
	require.NoError(t, err)
	assert.Equal(t, before, after)
	assert.Empty(t, residue(t, root))
}

// TestDumpAndSidecarSkipsState is the migration's combination: the §8.6
// re-dump writes exactly two files, because every write verb refreshes
// STATE.md in its own tail.
func TestDumpAndSidecarSkipsState(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)
	instance := filepath.Join(root, instanceDir)

	require.NoError(t, derived.New(instance, derived.Options{}).DumpAndSidecar(t.Context(), db))

	assert.True(t, exists(t, filepath.Join(instance, dumpFile)))
	assert.True(t, exists(t, filepath.Join(instance, hashFile)))
	assert.False(t, exists(t, filepath.Join(root, instanceDir, stateFile)))
}

// TestSidecarOnlyHashesGivenBytes is `load`'s combination: the sidecar
// records the bytes the caller loaded, not a fresh serialization, and
// nothing else is written.
func TestSidecarOnlyHashesGivenBytes(t *testing.T) {
	t.Parallel()
	root, _ := tracker(t)
	instance := filepath.Join(root, instanceDir)
	text := []byte("-- selftracked dump schema_version=1\n")

	require.NoError(t, derived.New(instance, derived.Options{}).Sidecar(text))

	sidecar, err := os.ReadFile(filepath.Join(instance, hashFile))
	require.NoError(t, err)
	sum := sha256.Sum256(text)
	assert.Equal(t, hex.EncodeToString(sum[:])+"\n", string(sidecar))
	assert.False(t, exists(t, filepath.Join(instance, dumpFile)))
	assert.False(t, exists(t, filepath.Join(root, instanceDir, stateFile)))
}

// TestStateOnlyWritesTheProjection is the standalone `state` verb's
// combination: STATE.md alone, byte-equal to its render, with no dump and
// no sidecar touched.
func TestStateOnlyWritesTheProjection(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)
	instance := filepath.Join(root, instanceDir)

	require.NoError(t, derived.New(instance, derived.Options{}).State(t.Context(), db))

	rendered, err := os.ReadFile(filepath.Join(root, instanceDir, stateFile))
	require.NoError(t, err)
	assert.Equal(t, wantState(t, db), rendered)
	assert.False(t, exists(t, filepath.Join(instance, dumpFile)))
	assert.False(t, exists(t, filepath.Join(instance, hashFile)))
	assert.Empty(t, residue(t, root))
}

// TestPlainStateWriteLandsTheSameBytes: init's unstaged STATE.md write is
// a different mechanism, not a different result.
func TestPlainStateWriteLandsTheSameBytes(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)

	w := derived.NewAtRoot(root, derived.Options{PlainStateWrite: true})
	require.NoError(t, w.All(t.Context(), db))

	rendered, err := os.ReadFile(filepath.Join(root, instanceDir, stateFile))
	require.NoError(t, err)
	assert.Equal(t, wantState(t, db), rendered)
	assert.Empty(t, residue(t, root))
}

// TestNewAtRootAddressesTheSameTracker: the two constructors name one
// tracker from its two ends, and must agree on every path.
func TestNewAtRootAddressesTheSameTracker(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)

	require.NoError(t, derived.NewAtRoot(root, derived.Options{}).All(t.Context(), db))
	fromRoot, err := os.ReadFile(filepath.Join(root, instanceDir, stateFile))
	require.NoError(t, err)

	require.NoError(t, os.Remove(filepath.Join(root, instanceDir, stateFile)))
	require.NoError(t, derived.New(filepath.Join(root, instanceDir), derived.Options{}).All(t.Context(), db))
	fromInstance, err := os.ReadFile(filepath.Join(root, instanceDir, stateFile))
	require.NoError(t, err)

	assert.Equal(t, fromRoot, fromInstance)
	assert.Equal(t,
		derived.NewAtRoot(root, derived.Options{}).StatePath(),
		derived.New(filepath.Join(root, instanceDir), derived.Options{}).StatePath())
}

// TestWrapNamesTheFailingStage: a call site's error prose is keyed to the
// stage, so each stage must report itself. A missing instance directory
// fails the dump write; a closed database fails the serialization.
func TestWrapNamesTheFailingStage(t *testing.T) {
	t.Parallel()
	root, db := tracker(t)
	instance := filepath.Join(root, instanceDir)

	var stages []derived.Stage
	opts := derived.Options{
		Wrap: func(stage derived.Stage, err error) error {
			stages = append(stages, stage)
			return err
		},
	}
	require.Error(t, derived.New(filepath.Join(root, "absent"), opts).All(t.Context(), db))
	assert.Equal(t, []derived.Stage{derived.StageDump}, stages)

	stages = nil
	require.NoError(t, db.Close())
	require.Error(t, derived.New(instance, opts).All(t.Context(), db))
	assert.Equal(t, []derived.Stage{derived.StageSerialize}, stages)

	stages = nil
	require.Error(t, derived.New(instance, opts).State(context.Background(), db))
	assert.Equal(t, []derived.Stage{derived.StageRender}, stages)
}
