package scaffold

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitInit makes root a git repo with hooks under .git/hooks, quiet.
func gitInit(t *testing.T, root string) {
	t.Helper()
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
}

// TestActivationCleanRepoPrintsTakeover is INV-419: a repo with no
// incumbent hooks and no core.hooksPath gets the takeover command and the
// trust note, and NOT a chaining recipe.
func TestActivationCleanRepoPrintsTakeover(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	out := hookActivation(context.Background(), root)
	if !strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("takeover command missing:\n%s", out)
	}
	if !strings.Contains(out, "execute on your machine") {
		t.Errorf("trust note missing:\n%s", out)
	}
	if strings.Contains(out, "|| exit $?") {
		t.Errorf("clean repo must not print a chaining recipe:\n%s", out)
	}
}

// TestActivationHooksPathSetSuppressesTakeover is INV-420/421/422/423/424:
// a set core.hooksPath means printing the takeover would disable the host
// gate, so init prints the chaining recipe — both hooks, exit-propagated
// pre-commit, top-placed post-commit, subprocess-not-source — and NOT the
// takeover command.
func TestActivationHooksPathSetSuppressesTakeover(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	if out, err := exec.Command("git", "-C", root, "config", "core.hooksPath", ".husky").CombinedOutput(); err != nil {
		t.Fatalf("git config: %v: %s", err, out)
	}
	out := hookActivation(context.Background(), root)
	if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("INV-420: takeover command must be suppressed when hooksPath is set:\n%s", out)
	}
	for _, want := range []string{
		// INV-422 exit propagation + the abandonment guard (amendment
		// `chaining-recipe-guards-abandonment`): the line lives in the
		// host's hook, so a deleted .selftracked/ must not exit 127.
		"[ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit || exit $?",
		"at the TOP of", // INV-423 top placement
		// INV-421 both hooks, post-commit guarded the same way.
		"[ ! -x .selftracked/hooks/post-commit ] || .selftracked/hooks/post-commit",
		"never `source`",          // INV-424 subprocess mandate
		"execute on your machine", // trust note
	} {
		if !strings.Contains(out, want) {
			t.Errorf("chaining recipe missing %q:\n%s", want, out)
		}
	}
}

// TestActivationFromSubdirSeesIncumbent guards the subdirectory resolution:
// a live incumbent hook lives at <top>/.git/hooks, but init may run from a
// subdirectory. Resolving the hooks dir via git (not a hardcoded
// <cwd>/.git/hooks) must still see the incumbent and print the chaining
// recipe, not the takeover that would disable it.
func TestActivationFromSubdirSeesIncumbent(t *testing.T) {
	t.Parallel()
	top := t.TempDir()
	gitInit(t, top)
	if err := os.WriteFile(filepath.Join(top, ".git", "hooks", "pre-commit"),
		[]byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(top, "sub")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	out := hookActivation(context.Background(), sub)
	if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("from a subdir, a top-level incumbent hook must still suppress takeover:\n%s", out)
	}
	if !strings.Contains(out, "|| exit $?") {
		t.Errorf("expected the chaining recipe from a subdir with an incumbent hook:\n%s", out)
	}
}

// TestActivationIncumbentHookSuppressesTakeover is INV-420's second trigger:
// a live incumbent pre-commit (no hooksPath) also forces the chaining recipe.
// A .sample template must NOT count as incumbent.
func TestActivationIncumbentHookSuppressesTakeover(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	hooks := filepath.Join(root, ".git", "hooks")

	// Git's shipped .sample is inert — still takeover.
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit.sample"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out := hookActivation(context.Background(), root); !strings.Contains(out, "git config core.hooksPath") {
		t.Errorf("a .sample hook must not count as incumbent:\n%s", out)
	}

	// A live pre-commit forces chaining.
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := hookActivation(context.Background(), root)
	if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("INV-420: live incumbent pre-commit must suppress takeover:\n%s", out)
	}
	if !strings.Contains(out, "|| exit $?") {
		t.Errorf("expected chaining recipe with an incumbent hook:\n%s", out)
	}
}

// TestActivationIncumbentProbeCoversTheGithooksSet pins the §9 disjunct the
// probe reads: the incumbent hook location is non-empty when it holds ANY
// hook git dispatches, not only pre-commit or post-commit. Each name below
// is a gate a host repository can carry alone, and each one used to be
// answered with the takeover command that disables it (#121).
//
// The mode column is deliberate and deliberately blind: §9 conditions this
// advice on the location being non-empty and states no executable-bit
// qualifier for it (the `[ ! -x … ]` semantics it does state govern the
// printed chaining guard). Suppression is the fail-safe direction, so a
// present-but-non-executable incumbent suppresses the takeover too.
func TestActivationIncumbentProbeCoversTheGithooksSet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		mode os.FileMode
	}{
		{"commit-msg", 0o755},
		{"prepare-commit-msg", 0o755},
		{"pre-push", 0o755},
		{"post-checkout", 0o755},
		{"pre-rebase", 0o644}, // mode-blind: still an incumbent
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			gitInit(t, root)
			hooks := filepath.Join(root, ".git", "hooks")
			if err := os.WriteFile(filepath.Join(hooks, tc.name),
				[]byte("#!/bin/sh\nexit 0\n"), tc.mode); err != nil {
				t.Fatal(err)
			}
			out := hookActivation(context.Background(), root)
			if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
				t.Errorf("an incumbent %s must suppress the takeover:\n%s", tc.name, out)
			}
			if !strings.Contains(out, "|| exit $?") {
				t.Errorf("expected the chaining recipe with an incumbent %s:\n%s", tc.name, out)
			}
		})
	}
}

// TestActivationNonHookFilesAreNotIncumbents is the other side of the probe:
// what makes the location "non-empty" is a hook git would dispatch, so the
// `*.sample` templates `git init` seeds and any stray file leave the
// takeover printing. Without this the takeover would never print at all,
// since a fresh `.git/hooks` is never an empty directory.
func TestActivationNonHookFilesAreNotIncumbents(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	hooks := filepath.Join(root, ".git", "hooks")
	for _, name := range []string{"pre-push.sample", "commit-msg.sample", "README", ".DS_Store"} {
		if err := os.WriteFile(filepath.Join(hooks, name), []byte("x\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A subdirectory that happens to carry a hook name is not a hook either.
	if err := os.MkdirAll(filepath.Join(hooks, "pre-commit"), 0o750); err != nil {
		t.Fatal(err)
	}
	out := hookActivation(context.Background(), root)
	if !strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("samples, stray files and directories must not count as incumbents:\n%s", out)
	}
}

// TestActivationCasedIncumbentHookSuppressesTakeover pins the case-folding
// the probe applies before the lookup (#121 follow-up). On a case-insensitive
// filesystem — macOS APFS by default, and Windows — a hook stored as
// `Pre-Commit` is opened and dispatched by git through its canonical
// lower-case path, so it is a LIVE gate that an unfolded exact-string lookup
// cannot see; init would then print the takeover that disables it.
//
// The fold is unconditional, and deliberately so: on a case-SENSITIVE
// filesystem `Pre-Commit` is not dispatched by git, so folding suppresses a
// takeover that would in fact have been safe there. That is the stated
// fail-safe direction — suppression only ever downgrades the advice to the
// chaining recipe, which is correct on both filesystems, and can never
// disable a gate. The assertion below therefore holds on either filesystem
// and needs no case-sensitivity probe.
//
// Empirical confirmation route for the live behaviour this pins (run outside
// the test, on a case-insensitive volume — confirm with
// `diskutil info / | grep -i "Case-sensitive"`): in a scratch repo write
// `.git/hooks/Pre-Commit` mode 0755, run `selftracked init`, and observe that
// the chaining recipe prints rather than the takeover command; committing in
// that repo shows git executing the cased file, which is what makes the
// takeover unsafe there.
func TestActivationCasedIncumbentHookSuppressesTakeover(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	hooks := filepath.Join(root, ".git", "hooks")
	if err := os.WriteFile(filepath.Join(hooks, "Pre-Commit"),
		[]byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := hookActivation(context.Background(), root)
	if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("a cased incumbent hook must suppress the takeover:\n%s", out)
	}
	if !strings.Contains(out, "|| exit $?") {
		t.Errorf("expected the chaining recipe with a cased incumbent hook:\n%s", out)
	}
}

// TestActivationSymlinkedIncumbentHookSuppressesTakeover pins the claim the
// probe's mode-blindness makes in passing: a symlink carrying a hook name
// counts as an incumbent. `DirEntry.Type()` reports ModeSymlink and never
// ModeDir, so the `IsDir` skip does not fire and the name matches — including
// for a DANGLING symlink, which git would not execute. That is the fail-safe
// direction (chaining advice is harmless; a wrongly printed takeover is not),
// and it was previously asserted only by comment.
func TestActivationSymlinkedIncumbentHookSuppressesTakeover(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	hooks := filepath.Join(root, ".git", "hooks")
	if err := os.Symlink(filepath.Join(root, "no-such-target"), filepath.Join(hooks, "pre-rebase")); err != nil {
		t.Skipf("symlinks unavailable on this filesystem: %v", err)
	}
	out := hookActivation(context.Background(), root)
	if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("a symlinked incumbent hook must suppress the takeover:\n%s", out)
	}
	if !strings.Contains(out, "|| exit $?") {
		t.Errorf("expected the chaining recipe with a symlinked incumbent hook:\n%s", out)
	}
}

// TestActivationUnreadableHooksDirSuppressesTakeover pins the probe's
// non-ErrNotExist branch: a hook location that exists but cannot be listed
// leaves the question "does a gate live here?" unanswered, and an unanswered
// question must not print the takeover that would disable one. Without this
// case an edit inverting that boolean goes green.
func TestActivationUnreadableHooksDirSuppressesTakeover(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("running as root: mode 000 does not deny reads")
	}
	root := t.TempDir()
	gitInit(t, root)
	hooks := filepath.Join(root, ".git", "hooks")
	if err := os.Chmod(hooks, 0o000); err != nil {
		t.Skipf("chmod unsupported on this filesystem: %v", err)
	}
	// Registered after t.TempDir's own cleanup, so it runs BEFORE the
	// directory removal that mode 000 would otherwise defeat.
	t.Cleanup(func() { _ = os.Chmod(hooks, 0o700) })
	if _, err := os.ReadDir(hooks); err == nil {
		t.Skip("chmod 000 did not deny listing on this filesystem")
	}
	out := hookActivation(context.Background(), root)
	if strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("an unreadable hook location must suppress the takeover:\n%s", out)
	}
	if !strings.Contains(out, "|| exit $?") {
		t.Errorf("expected the chaining recipe for an unreadable hook location:\n%s", out)
	}
}

// TestActivationMissingHooksDirPrintsTakeover pins the ErrNotExist branch:
// a hook location that does not exist holds no incumbent, so the disjunct
// is false and the takeover prints.
func TestActivationMissingHooksDirPrintsTakeover(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	gitInit(t, root)
	if err := os.RemoveAll(filepath.Join(root, ".git", "hooks")); err != nil {
		t.Fatal(err)
	}
	out := hookActivation(context.Background(), root)
	if !strings.Contains(out, "git config core.hooksPath .selftracked/hooks") {
		t.Errorf("a missing hook location holds no incumbent:\n%s", out)
	}
}
