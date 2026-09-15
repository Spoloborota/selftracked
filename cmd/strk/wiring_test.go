package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// TestShippedCatalogConvertsAPendingMarkerOnLoad drives the composition this
// file builds, end to end and through the dispatcher: `gate skip-mark` leaves
// a marker, `load` converts it. Both halves are otherwise tested against a
// stand-in for the other — internal/load injects a counting stub, and
// internal/verb calls the converter directly — so replacing the converter
// here with a no-op would break nothing anywhere else in the tree. It is
// caught here or in production.
func TestShippedCatalogConvertsAPendingMarkerOnLoad(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	// The registry run() installs, built from the same list.
	reg := &cli.Registry{}
	for _, v := range catalog() {
		if err := reg.Register(v); err != nil {
			t.Fatal(err)
		}
	}
	env := &cli.Env{Stdout: &discard{}, Stderr: &discard{}}
	for _, argv := range [][]string{
		{"init"},
		{"gate", "skip-mark"},
		{"dump"},
		{"load", "--force"},
	} {
		if code := cli.Run(reg, env, argv); code != 0 {
			t.Fatalf("strk %s exited %d", strings.Join(argv, " "), code)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, ".selftracked", "skip-pending")); !os.IsNotExist(err) {
		t.Fatalf("the load left the marker pending (stat err: %v)", err)
	}
	tracked, err := os.ReadFile(filepath.Join(dir, ".selftracked", "dump.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tracked), "gate-skip") {
		t.Fatal("the tracked dump carries no gate-skip row: the catalog's load ran no real converter")
	}
}
