// Package derived owns the write tail: the dump, STATE.md and the dump
// sidecar — the three generated files every mutating path regenerates
// after its commit (§6.1, §8.3). Before the phase-4 seam these three
// writes were spelled out at five call sites (the write pipeline, `load`,
// the migration's re-dump, `init` and the standalone `state` verb), each
// with its own copy of the order and of the staging semantics. They now
// share this one component: the order (dump → STATE.md → sidecar) and the
// temp-file-plus-rename staging live here, once, and are tested here,
// once, against a real database.
//
// The component does NOT unify the sites' error prose: each site wraps a
// stage's failure exactly as it did before, through Options.Wrap, because
// a refusal's text is part of the CLI's observable contract. Nor does it
// force the full triad on every caller — the sites need three different
// combinations (the whole triad, the dump-plus-sidecar pair, the sidecar
// alone, STATE.md alone), and each has its own method.
package derived

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/state"
	"github.com/Spoloborota/selftracked/internal/statepath"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

const (
	// instanceDir is the tracker directory (§3); STATE.md lives inside it by
	// default, at the repository root by the layout stage's choice (§9),
	// which the statepath resolver reads.
	instanceDir = instance.DirName

	// stateFileMode is the tracked-doc mode (§9): world-readable, matching
	// the scaffold's other generated files.
	stateFileMode = 0o644
)

// Stage names one step of the tail. A stage identifies where a failure
// happened, so a call site can wrap it in the words it used before the
// unification, and where the pipeline's §6.1 order trace fires.
type Stage string

const (
	// StageSerialize is the DB→dump-bytes render.
	StageSerialize Stage = "serialize"
	// StageDump is the dump.sql write. It is also the observed stage the
	// serialization belongs to: the pipeline traces one "dump" step for the
	// serialize-and-write pair, as it did before the unification.
	StageDump Stage = "dump"
	// StageRender is the DB→STATE.md-bytes render.
	StageRender Stage = "render"
	// StageState is the STATE.md write. Observed together with StageRender
	// as one "state" step.
	StageState Stage = "state"
	// StageSidecar is the dump.hash write.
	StageSidecar Stage = "sidecar"
)

// Options configures one Writer for its call site.
type Options struct {
	// Wrap wraps a stage's error in the site's own prose. A nil Wrap — and
	// a nil return from a non-nil Wrap — returns the error unchanged.
	Wrap func(stage Stage, err error) error

	// Observe, when set, is called immediately before each of the three
	// observable steps (StageDump, StageState, StageSidecar). It is the
	// write pipeline's INV-180 order trace; the other sites leave it nil.
	Observe func(stage Stage)

	// PlainStateWrite selects `init`'s STATE.md mechanism — a single
	// os.WriteFile — instead of the staged temp-plus-rename write the
	// pipeline and the `state` verb use. `init` writes STATE.md into a
	// repository it is creating, where there is no concurrent reader to
	// tear a write for, and its error prose names the file it failed on;
	// the flag keeps that behaviour byte-for-byte rather than quietly
	// upgrading it, which would be a change and not a refactor.
	PlainStateWrite bool
}

// Writer regenerates the derived files of one tracker.
type Writer struct {
	instance string // the .selftracked directory
	opts     Options
}

// New returns a Writer for the tracker whose instance directory is
// instance; STATE.md lands where the statepath resolver says (§9 stage 5).
func New(instance string, opts Options) *Writer {
	return &Writer{instance: instance, opts: opts}
}

// NewAtRoot returns a Writer for the tracker whose repository root is
// root — the same tracker New addresses, named from the other end (the
// form `init` and its --force refresh use, which know the root they are
// building).
func NewAtRoot(root string, opts Options) *Writer {
	return &Writer{instance: filepath.Join(root, instanceDir), opts: opts}
}

// All regenerates the whole triad in the §6.1 order: dump.sql, then
// STATE.md, then the sidecar. The order is load-bearing — the sidecar
// certifies the dump, so it is written last, and STATE.md sits between the
// two so a crash leaves the derived files stale, never a sidecar
// certifying a dump paired with a stale projection.
func (w *Writer) All(ctx context.Context, db *sql.DB) error {
	w.observe(StageDump)
	text, err := w.writeDump(ctx, db)
	if err != nil {
		return err
	}
	w.observe(StageState)
	if err := w.writeState(ctx, db); err != nil {
		return err
	}
	w.observe(StageSidecar)
	return w.writeSidecar(text)
}

// DumpAndSidecar regenerates the dump and its sidecar, without STATE.md —
// the §8.6 migration tail, which names exactly these two writes because
// every write verb refreshes STATE.md in its own §6.1 tail.
func (w *Writer) DumpAndSidecar(ctx context.Context, db *sql.DB) error {
	w.observe(StageDump)
	text, err := w.writeDump(ctx, db)
	if err != nil {
		return err
	}
	w.observe(StageSidecar)
	return w.writeSidecar(text)
}

// Sidecar records the SHA-256 of dump bytes the caller already has —
// `load`'s case, where the bytes are the tracked dump it just built the
// database from, not a fresh serialization (§8.4 names load as a sidecar
// writer).
func (w *Writer) Sidecar(text []byte) error {
	w.observe(StageSidecar)
	return w.writeSidecar(text)
}

// State regenerates STATE.md alone — the standalone state verb, which
// mutates no row and so writes no dump. It reads through a schema.Queryer,
// so a caller may hand it either the pool it already holds the exclusive
// lock on or a read transaction; a caller that must close the transaction
// before the file write uses RenderState and WriteStateText instead.
func (w *Writer) State(ctx context.Context, q schema.Queryer) error {
	w.observe(StageState)
	return w.writeState(ctx, q)
}

// RenderState returns STATE.md's bytes without writing them — the read half
// of State, split out so the standalone state verb can close its §3.1 read
// transaction before the file write starts. It observes StageState, the one
// step the render and the write are traced as together, at exactly the point
// State observes it; WriteStateText observes nothing, so the §6.1 order trace
// is unchanged.
func (w *Writer) RenderState(ctx context.Context, q schema.Queryer) ([]byte, error) {
	w.observe(StageState)
	return w.renderState(ctx, q)
}

// WriteStateText lands STATE.md bytes the caller already has — the write half
// of State, on the precedent Sidecar sets for a caller that holds the bytes.
func (w *Writer) WriteStateText(text []byte) error {
	return w.landState(text)
}

// StatePath is the file State writes, for a caller that names it in prose.
func (w *Writer) StatePath() string {
	return statepath.Resolve(w.instance)
}

// writeDump serializes the database and lands dump.sql, returning the
// bytes so the sidecar hashes exactly what was written.
func (w *Writer) writeDump(ctx context.Context, db *sql.DB) ([]byte, error) {
	text, err := dump.Serialize(ctx, db)
	if err != nil {
		return nil, w.wrap(StageSerialize, err)
	}
	if err := dump.WriteDumpFile(w.instance, text); err != nil {
		return nil, w.wrap(StageDump, err)
	}
	return text, nil
}

func (w *Writer) writeSidecar(text []byte) error {
	if err := dump.WriteSidecar(w.instance, text); err != nil {
		return w.wrap(StageSidecar, err)
	}
	return nil
}

// writeState renders the projection and lands STATE.md at the resolved
// location, staged unless the site asked for the plain write. The two halves are
// separate functions so a caller that must not hold a read transaction across
// the file write can take them one at a time.
func (w *Writer) writeState(ctx context.Context, q schema.Queryer) error {
	text, err := w.renderState(ctx, q)
	if err != nil {
		return err
	}
	return w.landState(text)
}

// renderState is the DB-to-bytes half: no file is touched here.
func (w *Writer) renderState(ctx context.Context, q schema.Queryer) ([]byte, error) {
	text, err := state.Render(ctx, q)
	if err != nil {
		return nil, w.wrap(StageRender, err)
	}
	return text, nil
}

// landState is the file half: the bytes are already rendered, so nothing here
// reads the database. It is the one place STATE.md lands, so a landed write
// is §6.1's `wrote_file` for every site — the standalone `state` verb
// included, which commits no row and writes no dump.
func (w *Writer) landState(text []byte) error {
	target := w.StatePath()
	if w.opts.PlainStateWrite {
		if err := os.WriteFile(target, text, stateFileMode); err != nil {
			return w.wrap(StageState, err)
		}
		telemetry.PublishWroteFile()
		return nil
	}
	if err := atomicWrite(w.instance, target, text); err != nil {
		return w.wrap(StageState, err)
	}
	telemetry.PublishWroteFile()
	return nil
}

func (w *Writer) wrap(stage Stage, err error) error {
	if w.opts.Wrap == nil {
		return err
	}
	if wrapped := w.opts.Wrap(stage, err); wrapped != nil {
		return wrapped
	}
	return err
}

func (w *Writer) observe(stage Stage) {
	if w.opts.Observe != nil {
		w.opts.Observe(stage)
	}
}

// atomicWrite lands bytes at target via a temp file in stagingDir and a
// rename — the rename is atomic on the local filesystems v0 targets.
// stagingDir is the instance directory, not the target's own (§9, amendment
// `the-ignore-file-lives-in-the-instance`): STATE.md's staging file sits
// where the instance's ignore file covers it, and the instance is a
// directory of the checkout, so the rename stays on one filesystem.
func atomicWrite(stagingDir, target string, text []byte) error {
	tmp, err := os.CreateTemp(stagingDir, filepath.Base(target)+".tmp-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(text); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", target, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	// STATE.md is a tracked, world-readable projection (§9) — 0644 like the
	// scaffold's other generated docs; os.CreateTemp makes the temp 0600.
	// chmod runs AFTER the rename, never before: the temp file is never
	// world-readable under its predictable name, and the final file only ever
	// transitions 0600→0644 (stricter→looser once in place), so no content is
	// exposed to other local users before it lands.
	if err := os.Chmod(target, stateFileMode); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	return nil
}
