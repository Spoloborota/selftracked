package load

import (
	"context"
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
	var stdout, stderr strings.Builder
	env := &cli.Env{Stdout: &stdout, Stderr: &stderr}
	if err := run(env, false, func(context.Context) error { calls++; return nil }); err != nil {
		t.Fatalf("load of a fresh dump: %v", err)
	}
	if calls != 1 {
		t.Fatalf("converter ran %d times, want 1", calls)
	}
}
