package verify

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestHookReferencesVariantTable is R11's variant table (INV-308, INV-496):
// the textual matcher must accept the canonical chaining line and its
// common hand-edited spellings, and must NOT match a reference that lives
// only inside a comment. Both directions are documented parent-project
// incident classes — a matcher blind to a spelling fails open silently in
// exactly the state it exists to warn about, and an over-eager one
// false-positives on a mere mention.
func TestHookReferencesVariantTable(t *testing.T) {
	t.Parallel()
	const name = "pre-commit"
	cases := []struct {
		label string
		line  string
		want  bool
	}{
		{"canonical", `exec .selftracked/hooks/pre-commit "$@"`, true},
		{"sh-prefixed", `sh .selftracked/hooks/pre-commit`, true},
		{"quoted-path", `"$(dirname "$0")/.selftracked/hooks/pre-commit"`, true},
		{"variable-prefixed", `HOOK=.selftracked/hooks/pre-commit; exec "$HOOK"`, true},
		{"trailing-inline-comment", `echo hi   # runs .selftracked/hooks/pre-commit`, false},
		{"whole-line-comment", `# .selftracked/hooks/pre-commit`, false},
		{"unrelated-hook", `exec ./other-tool --check`, false},
		{"empty", ``, false},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			t.Parallel()
			if got := hookReferences([]byte(c.line), name); got != c.want {
				t.Fatalf("hookReferences(%q) = %v, want %v", c.line, got, c.want)
			}
		})
	}
}

// TestHookReferencesMultiLine confirms a reference on any live line counts,
// and that a file whose only reference is commented out does not.
func TestHookReferencesMultiLine(t *testing.T) {
	t.Parallel()
	chained := "#!/bin/sh\nset -e\nexec .selftracked/hooks/post-commit \"$@\"\n"
	if !hookReferences([]byte(chained), "post-commit") {
		t.Fatal("a live reference on a later line must match")
	}
	commentedOnly := "#!/bin/sh\n# formerly: .selftracked/hooks/post-commit\nexec ./legacy-hook\n"
	if hookReferences([]byte(commentedOnly), "post-commit") {
		t.Fatal("a reference living only inside a comment must NOT match (false-silence direction)")
	}
}

// TestHookReferencesStatedResidual pins the accepted, unfixtured-in-spirit
// residual (INV-309): a quoted '#' inside a live string BEFORE the real
// reference defeats the naive after-'#' strip. This is asserted so the
// ceiling is visible and a future "fix" that changes it is a conscious
// decision, not an accident.
func TestHookReferencesStatedResidual(t *testing.T) {
	t.Parallel()
	line := `echo "#x"; .selftracked/hooks/pre-commit`
	if hookReferences([]byte(line), "pre-commit") {
		t.Fatal("stated residual changed: the naive strip now sees past a quoted '#' — update INV-309 deliberately")
	}
}

// TestHookLocationVariantTable is the LOCATION half of R11's variant table
// (§7's variant-table clause, rev 3.48). The matcher table above asks what a
// hook file says; these rows ask which directory git will run hooks from and
// what is actually in it — the amendment
// `r11-requires-the-location-to-exist` and its second-pass addendum, plus
// the fifth row `chaining-clause-requires-executability` adds. Four failure
// directions ride here, all fail-open before their amendment: a location
// that does not exist satisfying the rule by NAME, a relative
// `core.hooksPath` compared against the wrong base, a generated hook file
// git will not run because it carries no executable bit, and the same mode
// under the CHAINING clause — an incumbent wrapper git will not run either.
//
// The rows drive r11 itself against real repositories: the resolution is
// git's answer, not a string this test could have written both sides of.
//
// The SPELLING rows at the end (S8-B) close the gap between the two tables.
// §7 names one variant table, and the accepted hand-edited spellings, the
// two commented-reference directions and the unrelated hook were driven
// only against `hookReferences` — a unit whose caller decides whether its
// verdict reaches a finding at all. A spelling that the matcher accepts and
// the rule then discards (because the mode test, the location resolution or
// the per-hook loop swallows it) would leave the matcher table green and the
// gate silent, which is this rule's fail-open direction. Every spelling
// therefore rides end to end here too, including §16's must-not-match
// commented-out reference.
func TestHookLocationVariantTable(t *testing.T) {
	// t.Setenv, so no t.Parallel: r11 shells out to git, which would
	// otherwise read the developer's own global core.hooksPath.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	cases := []struct {
		label string
		// build lays out a repository and returns the tracker's instance dir.
		build func(t *testing.T) string
		// want is one entry per expected finding, in report order; each entry
		// lists substrings the finding must carry.
		want [][]string
	}{
		{
			label: "hooksPath-at-the-generated-dir-holding-both-hooks",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				gitIn(t, root, "config", "core.hooksPath", ".selftracked/hooks")
				return dir
			},
		},
		{
			label: "absolute-hooksPath-at-the-generated-dir",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				gitIn(t, root, "config", "core.hooksPath", filepath.Join(dir, "hooks"))
				return dir
			},
		},
		{
			// The hole the amendment closes: the value still NAMES the
			// generated directory, git runs no hook at all, and the lexical
			// comparison used to read that as "the location IS ours".
			label: "dangling-hooksPath-naming-the-generated-dir",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				gitIn(t, root, "config", "core.hooksPath", ".selftracked/hooks")
				return dir
			},
			want: [][]string{
				{"pre-commit hook is missing", "hooks"},
				{"post-commit hook is missing", "hooks"},
			},
		},
		{
			label: "generated-dir-missing-one-hook",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				if err := os.Remove(filepath.Join(dir, "hooks", "post-commit")); err != nil {
					t.Fatal(err)
				}
				gitIn(t, root, "config", "core.hooksPath", ".selftracked/hooks")
				return dir
			},
			want: [][]string{{"post-commit hook is missing"}},
		},
		{
			label: "generated-hook-without-the-executable-bit",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				if err := os.Chmod(filepath.Join(dir, "hooks", "pre-commit"), 0o640); err != nil {
					t.Fatal(err)
				}
				gitIn(t, root, "config", "core.hooksPath", ".selftracked/hooks")
				return dir
			},
			want: [][]string{{"pre-commit hook at", "is not executable"}},
		},
		{
			// Relativity, accepted side: the tracker sits one directory below
			// the repository root and the value is correct FROM THAT ROOT,
			// which is the only base git uses. It must compare equal.
			label: "relative-hooksPath-correct-from-the-repository-root",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, filepath.Join(root, "proj"))
				writeGeneratedPair(t, dir)
				gitIn(t, root, "config", "core.hooksPath", "proj/.selftracked/hooks")
				return dir
			},
		},
		{
			// Relativity, refused side: the same layout with a value that is
			// only right when read from the tracker's own directory. Git
			// resolves it at the repository root, finds nothing, and runs no
			// hook — so R11 must warn, however the string reads.
			label: "relative-hooksPath-correct-only-from-the-tracker-dir",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, filepath.Join(root, "proj"))
				writeGeneratedPair(t, dir)
				gitIn(t, root, "config", "core.hooksPath", ".selftracked/hooks")
				return dir
			},
			want: [][]string{
				{"pre-commit hook is missing"},
				{"post-commit hook is missing"},
			},
		},
		{
			label: "unset-hooksPath-with-no-incumbent-hooks",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				return dir
			},
			want: [][]string{
				{"pre-commit hook is missing"},
				{"post-commit hook is missing"},
			},
		},
		{
			// The second clause is untouched by the amendment: an incumbent
			// location whose hooks chain the generated pair still clears.
			label: "incumbent-location-with-both-hooks-chained",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				for _, name := range hookNames {
					writeExec(t, filepath.Join(root, ".git", "hooks", name),
						"#!/bin/sh\nexec .selftracked/hooks/"+name+" \"$@\"\n")
				}
				return dir
			},
		},
		{
			// TC-HOOKS-49 — the variant table's FIFTH existence-and-mode row
			// (amendment `chaining-clause-requires-executability`, rev 3.69),
			// and the asymmetry's own fixture: its neighbour
			// `generated-hook-without-the-executable-bit` warns on the
			// identical mode under the first clause. An incumbent location
			// whose wrappers chain the generated pair while carrying no
			// executable bit is a location git runs nothing from, so the
			// chaining clause carries the mode condition too and each hook is
			// reported exactly like an unchained one, the warning naming the
			// missing mode. This row pinned that state's SILENCE as a `char`
			// case until the amendment was ratified; it is now a contract.
			label: "incumbent-chained-wrappers-without-the-executable-bit",
			build: func(t *testing.T) string {
				t.Helper()
				root := initRepo(t)
				dir := trackerDir(t, root)
				writeGeneratedPair(t, dir)
				for _, name := range hookNames {
					writeNonExec(t, filepath.Join(root, "custom-hooks", name),
						"#!/bin/sh\nexec .selftracked/hooks/"+name+" \"$@\"\n")
				}
				gitIn(t, root, "config", "core.hooksPath", "custom-hooks")
				return dir
			},
			want: [][]string{
				{"pre-commit hook at", "is not executable"},
				{"post-commit hook at", "is not executable"},
			},
		},
		// --- the spelling rows: §7's matcher variants, driven end to end ---
		{
			// `sh <path>` instead of `exec <path>`: the same chain, one of
			// the hand-edited spellings §7 names.
			label: "incumbent-wrappers-sh-prefixed",
			build: incumbent(func(name string) string {
				return "#!/bin/sh\nsh .selftracked/hooks/" + name + "\n"
			}),
		},
		{
			// The `$(dirname "$0")` idiom a hand-written wrapper reaches for.
			label: "incumbent-wrappers-quoted-path",
			build: incumbent(func(name string) string {
				return "#!/bin/sh\n\"$(dirname \"$0\")/.selftracked/hooks/" + name + "\" \"$@\"\n"
			}),
		},
		{
			label: "incumbent-wrappers-variable-prefixed",
			build: incumbent(func(name string) string {
				return "#!/bin/sh\nHOOK=.selftracked/hooks/" + name + "; exec \"$HOOK\" \"$@\"\n"
			}),
		},
		{
			// §16's must-not-match commented-out reference, at the rule's
			// own level: the wrapper names the counterpart on a `#` line and
			// runs something else. Silence here is the fail-open direction —
			// a disabled chain reading as a live one.
			label: "incumbent-wrappers-referencing-only-in-a-whole-line-comment",
			build: incumbent(func(name string) string {
				return "#!/bin/sh\n# formerly: .selftracked/hooks/" + name + "\nexec ./legacy-hook\n"
			}),
			want: [][]string{
				{"pre-commit hook does not chain .selftracked/hooks/pre-commit"},
				{"post-commit hook does not chain .selftracked/hooks/post-commit"},
			},
		},
		{
			// The subtler half of the same direction: a LIVE line whose only
			// reference sits after an inline `#`. A naive
			// line-starts-with-`#` filter plus a substring search calls this
			// chained.
			label: "incumbent-wrappers-referencing-only-after-an-inline-comment",
			build: incumbent(func(name string) string {
				return "#!/bin/sh\necho building   # runs .selftracked/hooks/" + name + "\n"
			}),
			want: [][]string{
				{"pre-commit hook does not chain .selftracked/hooks/pre-commit"},
				{"post-commit hook does not chain .selftracked/hooks/post-commit"},
			},
		},
		{
			// §7's "an unrelated hook (must warn)": the location holds a
			// runnable hook of the host project's own that chains nothing.
			label: "incumbent-location-holding-an-unrelated-hook",
			build: incumbent(func(_ string) string {
				return "#!/bin/sh\nexec ./other-tool --check\n"
			}),
			want: [][]string{
				{"pre-commit hook does not chain .selftracked/hooks/pre-commit"},
				{"post-commit hook does not chain .selftracked/hooks/post-commit"},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			got, err := r11(context.Background(), c.build(t))
			if err != nil {
				t.Fatalf("r11: %v", err)
			}
			if len(got) != len(c.want) {
				t.Fatalf("%d findings, want %d: %v", len(got), len(c.want), got)
			}
			for i, want := range c.want {
				if got[i].Rule != ruleR11 {
					t.Fatalf("finding %d is %s, want R11", i, got[i].Rule)
				}
				for _, frag := range want {
					if !strings.Contains(got[i].Message, frag) {
						t.Fatalf("finding %d = %q, want it to carry %q", i, got[i].Message, frag)
					}
				}
			}
		})
	}
}

// incumbent builds the layout every spelling row shares: the generated pair
// installed, `core.hooksPath` unset so git's own `.git/hooks` is the
// effective location, and a wrapper of the row's spelling in it — EXECUTABLE,
// so the chaining clause's mode condition never decides a spelling row and
// the verdict is the matcher's alone.
func incumbent(body func(name string) string) func(t *testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		root := initRepo(t)
		dir := trackerDir(t, root)
		writeGeneratedPair(t, dir)
		for _, name := range hookNames {
			writeExec(t, filepath.Join(root, ".git", "hooks", name), body(name))
		}

		return dir
	}
}

// initRepo is a fresh git repository in a temp directory.
func initRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gitIn(t, root, "init")
	return root
}

// trackerDir creates base/.selftracked (base included) and returns it. The
// rule reads no database, so the directory alone is the tracker r11 needs.
func trackerDir(t *testing.T, base string) string {
	t.Helper()
	dir := filepath.Join(base, ".selftracked")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	return dir
}

// writeGeneratedPair installs the two hooks §9 generates, executable.
func writeGeneratedPair(t *testing.T, dir string) {
	t.Helper()
	for _, name := range hookNames {
		writeExec(t, filepath.Join(dir, "hooks", name), "#!/bin/sh\nexit 0\n")
	}
}

// writeExec writes body at path (creating its directory) and makes it
// executable — the mode git requires before it will run a hook.
func writeExec(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o750); err != nil {
		t.Fatal(err)
	}
}

// writeNonExec writes body at path (creating its directory) with mode 0644 —
// readable, and exactly the mode git refuses to run a hook in. Its only
// caller is the fifth existence-and-mode row above, which needs a file that
// IS a wrapper and is NOT runnable.
func writeNonExec(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
}

// gitIn runs git in dir, failing the test on a non-zero exit.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
