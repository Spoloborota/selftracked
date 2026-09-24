package dump

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/instance"
	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/internal/telemetry"
)

// Paths inside the instance directory (§3). The sidecar is per-machine
// and gitignored; the dump is the tracked review surface.
const (
	instanceDir = instance.DirName
	dbFile      = "db.sqlite"
	dumpFile    = "dump.sql"
	hashFile    = "dump.hash"

	// sidecarMode: the sidecar is a per-machine scratch value; owner-only
	// is the least surprising permission for it.
	sidecarMode = 0o600
)

// Verb returns the §6.2 `dump [--stdout]` catalog entry.
func Verb() cli.Verb {
	var stdout bool
	return cli.Verb{
		Name: "dump",
		Subs: []cli.Sub{{
			Arity: 0,
			Usage: "dump [--stdout] [--json]",
			Flags: func(fs *flag.FlagSet) {
				fs.BoolVar(&stdout, "stdout", false, "print the dump instead of writing it")
			},
			Run: func(e *cli.Env, _ []string, _ *flag.FlagSet) error {
				return run(e, stdout)
			},
			Help: cli.Help{
				Summary: "rewrite the deterministic SQL dump",
				Group:   cli.GroupRepo,
				Writes:  cli.WritesYes,
				What:    ".selftracked/dump.sql; nothing with --stdout",
				Notes: "  --stdout prints the dump instead of writing it; with --json the dump\n" +
					"  rides as a string inside the one document.\n",
				Examples: []cli.Example{{Cmd: "strk dump"}, {Cmd: "strk dump --stdout"}},
			},
		}},
	}
}

// afterReadClose is a test-only seam at the one point that pins "the read
// pass, never the output" as the lock's cost bound: the read transaction is
// already closed and no output byte has been written yet. nil in
// production; an in-package test sets it to prove the close happened here
// and not on a defer behind the write.
var afterReadClose func(tx *sql.Tx)

func run(e *cli.Env, stdout bool) error {
	dir := instanceDir
	dbPath := filepath.Join(dir, dbFile)
	if _, err := os.Stat(dbPath); err != nil {
		return &cli.CodedError{
			Code:    "not-found",
			Message: instance.NotFoundMessage(dbPath), Status: 1,
		}
	}
	db, err := schema.OpenRead(dbPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", dbPath, err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	tx, err := schema.BeginRead(ctx, db)
	if err != nil {
		return fmt.Errorf("dump: %w", err)
	}
	text, serr := Serialize(ctx, tx)
	// The read pass is over, so the SHARED lock goes back NOW — before the
	// output branch below, not on a defer that would run after it (§3.1).
	// Under --stdout the write target is a real pipe: a defer would hold the
	// lock for as long as the consumer takes to drain, turning a cost bounded
	// by the read into one bounded by nothing.
	_ = tx.Rollback()
	if afterReadClose != nil {
		afterReadClose(tx)
	}
	if serr != nil {
		return serr
	}
	if stdout {
		if e.JSON {
			// `--stdout` makes the dump ITSELF the verb's output, and a dump
			// is not JSON — so under --json it rides as the one document's
			// single string value rather than beside it (§6.1, task #108).
			//nolint:wrapcheck // the encoder's prose is the contract
			return cli.EmitJSON(e, map[string]any{"dump": string(text), "bytes": len(text)})
		}
		_, err := e.Stdout.Write(text)
		return err //nolint:wrapcheck // the write target is the caller's own stream
	}
	if err := WriteFiles(dir, text); err != nil {
		return err
	}
	if e.JSON {
		// The file arm prints NOTHING on success in text mode, so the
		// document states what it wrote: the two derived paths and the size
		// a caller would otherwise stat.
		return cli.EmitJSON(e, map[string]any{ //nolint:wrapcheck // the encoder's prose is the contract
			"path": filepath.Join(dir, dumpFile), "sidecar": filepath.Join(dir, hashFile), "bytes": len(text),
		})
	}
	return nil
}

// WriteFiles lands the dump and its sidecar the §8.3 way: render to a
// temp file, atomic rename, then the sidecar hash — a crash between the
// steps leaves derived files stale, never torn, and the next writer
// regenerates them. The write-verb pipeline does NOT use this composite:
// §6.1 puts STATE.md between the dump and the sidecar, so the pipeline
// calls WriteDumpFile and WriteSidecar around its renderer instead.
func WriteFiles(dir string, text []byte) error {
	if err := WriteDumpFile(dir, text); err != nil {
		return err
	}
	return WriteSidecar(dir, text)
}

// WriteDumpFile lands dump.sql alone via temp + atomic rename.
func WriteDumpFile(dir string, text []byte) error {
	target := filepath.Join(dir, dumpFile)
	tmp, err := os.CreateTemp(dir, dumpFile+".tmp-*")
	if err != nil {
		return fmt.Errorf("dump: temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(text); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("dump: write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("dump: close temp: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("dump: rename: %w", err)
	}
	// The one place the tracked dump lands, so every path that regenerates
	// it — a write verb's tail, `dump`, `init`, the migration — is §6.1's
	// `wrote_file` without a flag of its own.
	telemetry.PublishWroteFile()
	return nil
}

// SidecarMatches reports whether the sidecar records exactly these dump
// bytes — §8.4's first arm, shared so the version gate and the pipeline
// hash the same way. A missing or unreadable sidecar does not match (the
// divergent-by-default posture).
func SidecarMatches(dir string, text []byte) bool {
	recorded, err := os.ReadFile(filepath.Join(dir, hashFile)) //nolint:gosec // fixed .selftracked path
	if err != nil {
		return false
	}
	sum := sha256.Sum256(text)
	return hex.EncodeToString(sum[:]) == strings.TrimSpace(string(recorded))
}

// WriteSidecar records the SHA-256 of the dump these bytes came from —
// §8.4 names init, write verbs, dump and load as its writers; the
// divergence matrix that READS it is S8b's.
func WriteSidecar(dir string, text []byte) error {
	sum := sha256.Sum256(text)
	sidecar := filepath.Join(dir, hashFile)
	content := []byte(hex.EncodeToString(sum[:]) + "\n")
	if err := os.WriteFile(sidecar, content, sidecarMode); err != nil {
		return fmt.Errorf("dump: sidecar: %w", err)
	}
	return nil
}
