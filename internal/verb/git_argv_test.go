package verb

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The verb package's half of task #164's git-argv sweep (ADR-0001 class 1,
// widened by the owner-ratified amendment `stale-since-guard-is-stated`:
// ANY value the verb did not itself compose — repository- or caller-supplied
// — reaching a git subprocess as an OPTION rather than as data). The sweep
// itself is docs/research/2026-08-11-git-argv-sweep.md; these are the tests
// for the defended sites that had none.
//
// `stale`'s `--since` guard already had one
// (internal/cli/testdata/git-argv-guards.txtar) and R5's has
// internal/verify/r5_argv_test.go. The three sites below were defended in
// code and asserted nowhere, which by §7's own standard — "a gate that
// cannot fail is decoration" — left three defenses no one could tell from
// their own absence.
//
// Each test carries a CONTROL that runs the same git command WITHOUT the
// defense and requires it to misbehave. Without the control, a test that
// passes proves only that git accepted the argv, which it would also do if
// the shape were harmless and the defense pointless.

// TestMoveFilesTerminatesOptionsBeforeTheRoots covers
// internal/verb/dict.go's `git mv -- <old> <new>`. Both roots come from the
// path dictionary, which a loaded dump supplies, and `pathroot.Bound`
// admits a leading dash (it refuses absolute, escaping, whole-repo and
// backslash-bearing roots — not option-shaped ones), so a leading-dash root
// is a reachable stored value and `--` is the whole defense.
func TestMoveFilesTerminatesOptionsBeforeTheRoots(t *testing.T) {
	dir := gitRepo(t)
	const oldRoot = "-force"

	seedTrackedDir(t, dir, oldRoot)

	if err := moveFiles(context.Background(), oldRoot, "moved"); err != nil {
		t.Fatalf("a leading-dash root must reach git mv as a PATH: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "moved", "note.md")); err != nil {
		t.Fatalf("the move did not land: %v", err)
	}

	// Control: the same two roots without the `--`, which is what the site
	// would hand git if the terminator were dropped.
	seedTrackedDir(t, dir, oldRoot)
	cmd := exec.CommandContext(t.Context(), "git", "mv", oldRoot, "unmoved")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("control: git mv accepted %q as a path without the terminator: %s", oldRoot, out)
	}
}

// TestHasTrackedFilesTerminatesOptionsBeforeTheRoot covers
// internal/verb/dict.go's git ls-files -- <root>, the transport precheck the
// amendment git-mv-needs-a-tracked-file adds beside git mv. It is the same
// class-1 site as its neighbour above: the root is a dictionary value a
// loaded dump can supply, pathroot.Bound admits a leading dash, and the
// terminator is the whole defense.
func TestHasTrackedFilesTerminatesOptionsBeforeTheRoot(t *testing.T) {
	dir := gitRepo(t)
	const root = "-force"

	seedTrackedDir(t, dir, root)

	if !hasTrackedFiles(context.Background(), root) {
		t.Fatalf("a leading-dash root must reach git ls-files as a PATH")
	}

	// Control: the same root without the `--`, which is what the site would
	// hand git if the terminator were dropped.
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", root)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("control: git ls-files accepted %q as a path without the terminator: %s", root, out)
	}
}

// TestFirstCommitDateTerminatesOptionsBeforeTheFile covers
// internal/verb/import_dates.go's `git log --format=%%aI --follow -- <file>`.
// The file is the operator's own `--file` argument, and the widened class 1
// covers caller-supplied values too, so the `--` is the defense — a
// corpus named like an option must be read as a path.
func TestFirstCommitDateTerminatesOptionsBeforeTheFile(t *testing.T) {
	dir := gitRepo(t)
	const corpus = "-oneline"

	commitPath(t, dir, corpus, "2026-02-02T00:00:00+00:00")

	got, ok := firstCommitDate(context.Background(), corpus)
	if !ok {
		t.Fatal("a leading-dash corpus path must reach git log as a PATH")
	}
	if got[:dayLen] != "2026-02-02" {
		t.Fatalf("bound = %q, want the commit's author date", got)
	}

	// Control: without the terminator git reads the name as an option.
	cmd := exec.CommandContext(t.Context(), "git", "log", "--format=%aI", "--follow", corpus)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("control: git log accepted %q as a path without the terminator: %s", corpus, out)
	}
}

// TestAuthorDateOnlyEverSeesAShaShapedToken covers
// internal/verb/import_dates.go's `git show -s --format=%%aI <sha>^{commit}`,
// the one git site whose argument is a REVISION. A revision cannot be
// defended with `--`: after the terminator git reads a pathspec, so the
// citation would stop resolving. The defense is therefore shape-binding —
// `gitDate` runs only for `ccCitation`, which requires every token to match
// `shaShape` (7-40 hex digits) — and this test is what makes that binding a
// gate instead of a comment.
func TestAuthorDateOnlyEverSeesAShaShapedToken(t *testing.T) {
	// Two families. The first is plainly option-shaped; the second is the
	// one a widened shape would let through — tokens built only from hex
	// digits and a leading dash, which read as an object name at a glance
	// and reach git as a flag.
	optionShaped := []string{
		"--output=/dev/null",
		"-o/dev/null",
		"--upload-pack=touch pwned",
		"-c",
		"--exec=x",
		"--output=x..--output=y",
		"-e0decaf",
		"--eeeeeee",
		"-deadbee..-deadbef",
	}
	for _, cell := range optionShaped {
		if got := classifyCommits(cell); got == ccCitation {
			t.Errorf("commits cell %q classified as a citation; git resolution would run on it", cell)
		}
		for _, tok := range commitTokens(cell) {
			for _, endpoint := range citationEndpoints(tok) {
				if strings.HasPrefix(endpoint, "-") && shaShape.MatchString(endpoint) {
					t.Errorf("shaShape admitted the option-shaped endpoint %q", endpoint)
				}
			}
		}
	}

	// gitDate is the only caller of authorDate, and it is a no-op for every
	// class but ccCitation — so an option-shaped cell reaches no subprocess
	// even if a caller misclassifies it.
	im := &importer{}
	for _, kind := range []commitClass{ccEmpty, ccLegacy, ccPlaceholder} {
		date, unresolved, unreachable := im.gitDate(context.Background(), "--output=/dev/null", kind)
		if date != "" || unresolved != nil || unreachable != nil {
			t.Errorf("gitDate resolved a non-citation cell of class %v: %q %v %v", kind, date, unresolved, unreachable)
		}
	}

	// The positive control: the shape that IS admitted still resolves, so
	// the test above is not passing because nothing ever resolves.
	dir := gitRepo(t)
	sha := commitAt(t, dir, "2026-02-03T10:00:00Z", "2026-02-03T11:00:00Z")
	if got := classifyCommits(sha); got != ccCitation {
		t.Fatalf("a bare sha must classify as a citation, got %v", got)
	}
	date, unresolved, unreachable := im.gitDate(context.Background(), sha, ccCitation)
	if date == "" || unresolved != nil || unreachable != nil {
		t.Fatalf("the admitted shape must resolve: %q %v %v", date, unresolved, unreachable)
	}
}

// commitPath writes and commits one file whose NAME is option-shaped. It is
// a local helper rather than import_test.go's writeAndCommit because that
// one stages with `git add <name>` — which is itself the shape this file
// exists to be careful about, and which git refuses here.
func commitPath(t *testing.T, dir, name, authorDate string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", name)
	cmd := exec.CommandContext(t.Context(), "git", "commit", "-q", "-m", "c")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+authorDate, "GIT_COMMITTER_DATE="+authorDate)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}
}

// seedTrackedDir creates dir/name holding one tracked file, so `git mv` has
// a source under version control to move.
func seedTrackedDir(t *testing.T, dir, name string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dir, name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name, "note.md"), []byte("note\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--", name)
}
