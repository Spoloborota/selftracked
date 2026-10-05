package dump_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/schema"
)

func TestHeaderVersionIsStrict(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		line string
		want int
		ok   bool
	}{
		{"real header", "-- selftracked dump schema_version=3 tasks=0 artifacts=0", 3, true},
		{"no prefix", "schema_version=3 tasks=0", 0, false},
		{"zero version", "-- selftracked dump schema_version=0 tasks=0 artifacts=0", 0, false},
		{"negative", "-- selftracked dump schema_version=-1 tasks=0 artifacts=0", 0, false},
		{"non-integer", "-- selftracked dump schema_version=x tasks=0 artifacts=0", 0, false},
		{"missing field", "-- selftracked dump tasks=0 artifacts=0", 0, false},
		{"empty", "", 0, false},
	}
	for _, c := range cases {
		v, ok := dump.HeaderVersion(c.line)
		if v != c.want || ok != c.ok {
			t.Errorf("%s: HeaderVersion(%q) = (%d,%v), want (%d,%v)", c.name, c.line, v, ok, c.want, c.ok)
		}
	}
}

func TestTrackedHeaderVersionBoundsTheRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	// A missing dump is not a header.
	if v, ok := dump.TrackedHeaderVersion(dir); ok || v != 0 {
		t.Fatalf("missing dump: (%d,%v), want (0,false)", v, ok)
	}

	// A real header parses.
	header := "-- selftracked dump schema_version=7 tasks=0 artifacts=0\nrest\n"
	if err := os.WriteFile(filepath.Join(dir, "dump.sql"), []byte(header), 0o600); err != nil {
		t.Fatal(err)
	}
	if v, ok := dump.TrackedHeaderVersion(dir); !ok || v != 7 {
		t.Fatalf("real header: (%d,%v), want (7,true)", v, ok)
	}

	// A first line with no newline inside the 4 KiB bound is not a
	// strk header — reported explicitly, not via an ignored
	// scanner error (an S11 close-review finding).
	huge := "-- selftracked dump schema_version=99 " + strings.Repeat("x", 8192)
	if err := os.WriteFile(filepath.Join(dir, "dump.sql"), []byte(huge), 0o600); err != nil {
		t.Fatal(err)
	}
	if v, ok := dump.TrackedHeaderVersion(dir); ok || v != 0 {
		t.Fatalf("oversized first line: (%d,%v), want (0,false)", v, ok)
	}
}

// TestHeaderSinceReadsTheOptionalField: `since` is the first release that
// compiles the dump's schema (§8.1; amendment
// schema-migration-is-honest-and-self-describing). A header without it — a
// v1 or v2 header, or one with no prefix — yields the empty string.
func TestHeaderSinceReadsTheOptionalField(t *testing.T) {
	t.Parallel()
	cases := []struct{ line, want string }{
		{"-- selftracked dump schema_version=3 tasks=0 artifacts=0 since=0.1.0 body_sha256=e3b0", "0.1.0"},
		{"-- selftracked dump schema_version=2 tasks=0 artifacts=0 body_sha256=e3b0", ""},
		{"schema_version=3 since=0.1.0", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := dump.HeaderSince(c.line); got != c.want {
			t.Errorf("HeaderSince(%q) = %q, want %q", c.line, got, c.want)
		}
	}
	// The current schema's release is the one the serializer writes.
	if r, ok := dump.SinceRelease(schema.Version); !ok || r == "" {
		t.Fatalf("the compiled schema v%d must name its first release", schema.Version)
	}
	if _, ok := dump.SinceRelease(1); ok {
		t.Fatal("schema v1 was never released and must name none")
	}
	named := dump.UpgradeInstruction("1.2.3")
	if dump.UpgradeInstruction("") != "upgrade strk" || !strings.Contains(named, "upgrade strk to 1.2.3 or newer") {
		t.Fatal("UpgradeInstruction: bare without a release, the release when given")
	}
}

func TestTrackedHeaderSinceReadsTheTrackedDump(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if got := dump.TrackedHeaderSince(dir); got != "" {
		t.Fatalf("missing dump: %q, want empty", got)
	}
	header := "-- selftracked dump schema_version=7 tasks=0 artifacts=0 since=4.5.6 body_sha256=x\nrest\n"
	if err := os.WriteFile(filepath.Join(dir, "dump.sql"), []byte(header), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := dump.TrackedHeaderSince(dir); got != "4.5.6" {
		t.Fatalf("TrackedHeaderSince = %q, want 4.5.6", got)
	}
}
