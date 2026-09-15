package load

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// noConvert is the no-op marker converter for the load tests that are not
// about the conversion: the real one lives in internal/verb and the loader
// must not import it (see Converter).
func noConvert(context.Context) error { return nil }

// TestLoadRunsTheInjectedConverter guards the seam INV-277 rests on: the
// converter the catalog hands to Verb is what `load` runs after a
// successful rebuild. Wiring it is a compile-time obligation at every call
// site; that it is actually CALLED — once, and only when the load landed —
// is what this test pins.
func TestLoadRunsTheInjectedConverter(t *testing.T) {
	text := freshDumpText(t)
	dir := t.TempDir()
	inst := filepath.Join(dir, instanceDir)
	if err := os.MkdirAll(inst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inst, dumpFile), text, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	calls := 0
	landed, size := false, int64(0)
	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	err := run(env, false, func(context.Context) error {
		calls++
		// The converter writes its events row into the database THIS load put
		// in place, so what it must observe at the moment it runs is that
		// database: present, and holding the built schema rather than nothing.
		// A call moved anywhere above land — to the top of run, before the
		// refusal gates, before the rename — sees no file here.
		if info, serr := os.Stat(filepath.Join(instanceDir, dbFile)); serr == nil {
			landed, size = true, info.Size()
		}

		return nil
	})
	if err != nil {
		t.Fatalf("load of a fresh dump: %v", err)
	}
	if calls != 1 {
		t.Fatalf("converter ran %d times, want 1", calls)
	}
	if !landed || size == 0 {
		t.Fatalf("the converter ran before the load landed: database present=%v, %d bytes", landed, size)
	}
}

// TestARefusedLoadRunsTheConverterZeroTimes is the negative half of the same
// claim: a load that refuses converts nothing. The marker describes a skip
// the tracked history has not absorbed yet, and a run that replaced no
// database has no place to put it — so the count that matters here is zero,
// not one.
func TestARefusedLoadRunsTheConverterZeroTimes(t *testing.T) {
	text := freshDumpText(t)
	dir := t.TempDir()
	inst := filepath.Join(dir, instanceDir)
	if err := os.MkdirAll(inst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inst, dumpFile), text, 0o644); err != nil {
		t.Fatal(err)
	}
	// An incumbent database is all refuseUnforcedReplace needs: plain `load`
	// refuses before anything is parsed, built or renamed.
	if err := os.WriteFile(filepath.Join(inst, dbFile), []byte("incumbent"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	calls := 0
	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	err := run(env, false, func(context.Context) error { calls++; return nil })
	var coded *cli.CodedError
	if !errors.As(err, &coded) {
		t.Fatalf("load over an incumbent database without --force: %v", err)
	}
	if coded.Status != 1 || coded.Code != "exists" {
		t.Fatalf("refused %d/%s, want 1/exists", coded.Status, coded.Code)
	}
	if calls != 0 {
		t.Fatalf("a refused load ran the converter %d times, want 0", calls)
	}
}

// TestANilConverterIsRefusedBeforeAnythingIsTouched pins what the type system
// cannot: Converter is a bare func type, so a catalog CAN be built without
// one. Unguarded, that build reached the call at the end of run and panicked
// there — with the database already replaced, the one state a wiring mistake
// must not be able to produce. The refusal comes first, and nothing is
// touched.
func TestANilConverterIsRefusedBeforeAnythingIsTouched(t *testing.T) {
	text := freshDumpText(t)
	dir := t.TempDir()
	inst := filepath.Join(dir, instanceDir)
	if err := os.MkdirAll(inst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inst, dumpFile), text, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	err := run(env, true, nil)
	if !errors.Is(err, errNoConverter) {
		t.Fatalf("a load with no converter wired: %v", err)
	}
	if _, serr := os.Stat(filepath.Join(inst, dbFile)); !os.IsNotExist(serr) {
		t.Fatalf("the refused load left a database behind (stat err: %v)", serr)
	}
	if stdout.Len() != 0 {
		t.Fatalf("the refused load printed %q", stdout.String())
	}
}
