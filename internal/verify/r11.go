package verify

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Spoloborota/selftracked/internal/rules"
)

// hookNames are the two hooks §9 chains. R11 checks each independently, so
// the pre-commit-chained-but-post-commit-not state is caught.
var hookNames = []string{"pre-commit", "post-commit"}

// ruleR11 is this rule's name in every finding it files.
const ruleR11 = "R11"

// execBits are the three executable permission bits. A hook with none of
// them set is a file git will not run, whatever it contains.
const execBits = 0o111

// pathClip bounds a path echoed into a finding: `core.hooksPath` is
// operator-supplied text of no fixed length, and a rule's message is read in
// a terminal. Clipped by RUNE so a multi-byte character is never cut in half.
const pathClip = 80

// r11 (advisory) is §7's per-machine gate-inactive warning. For each hook,
// the effective location (core.hooksPath when set, else <git-dir>/hooks)
// must either BE .selftracked/hooks or hold a hook file that references its
// .selftracked/hooks/ counterpart OUTSIDE a comment (best-effort textual
// detection, §9). Each unchained hook is named. Advisory names what its
// FINDINGS are: an unchained hook is reported and never sets the exit code —
// a fresh clone that has not installed hooks is a warning, not a broken
// tracker. It is not a promise about the rule (task #98): when the effective
// hook location cannot be DETERMINED at all — `base` is in no git repository,
// so gitDirOf fails — this function returns an error rather than a finding,
// and that error aborts the verify run through §6.1's environment class. The
// two are different claims: nothing R11 can conclude fails the run, and a
// run in which R11 can conclude nothing is not a run it reports on.
//
// Since rev 3.48 (amendment `r11-requires-the-location-to-exist`) the first
// clause carries an existence-and-mode condition: "being" .selftracked/hooks
// means RESOLVING — against the repository root, wherever verify runs — to a
// directory that holds the generated pre-commit and post-commit as
// executable files, "never matching the path string". A location that does
// not exist, exists without a hook file, or holds one git would not run is
// reported per hook exactly like an unchained one, the warning naming what
// is missing. The lexical comparison this rule used to fall back on made a
// dangling core.hooksPath — the exact condition R11 exists to warn about —
// satisfy the rule by name and silenced it.
//
// Since rev 3.69 (security-class amendment
// `chaining-clause-requires-executability`) the SECOND clause carries that
// same mode condition: a hook file at an incumbent location counts as
// chaining its .selftracked/hooks/ counterpart only if it is itself a file
// git would run, and a wrapper that references the counterpart without an
// executable bit is reported per hook exactly like an unchained one, the
// warning naming the missing mode. The symmetry is the rule's subject —
// R11 asks whether the gate is live on THIS machine, and the executable bit
// is what decides it under either clause — so confining the condition to the
// location `verify` generates left the half an operator built by hand, the
// half likelier to carry a mode mistake, reading as an active gate while git
// ran nothing.
func r11(ctx context.Context, dir string) ([]rules.Violation, error) {
	base := filepath.Dir(dir)
	hooksDir, err := effectiveHooksDir(ctx, base)
	if err != nil {
		return nil, err
	}
	// The effective location IS our hooks dir only if both resolve to the
	// same real directory; when it does, the per-hook test is existence and
	// mode rather than textual chaining.
	generated := samePath(hooksDir, filepath.Join(dir, "hooks"))
	var out []rules.Violation
	for _, name := range hookNames {
		if msg := hookFinding(hooksDir, name, generated); msg != "" {
			out = append(out, rules.Violation{Rule: ruleR11, Message: msg})
		}
	}
	return out, nil
}

// hookFinding is R11's per-hook verdict at the effective location: the empty
// string when the gate is active for that hook, else the warning naming what
// is missing. generated says whether the location resolved to our own
// .selftracked/hooks — the first clause, where the file must be present and
// executable; otherwise the second clause applies and the file must chain
// its counterpart AND be executable, the two clauses sharing that mode
// condition since rev 3.69.
func hookFinding(hooksDir, name string, generated bool) string {
	path := filepath.Join(hooksDir, name)
	info, err := os.Stat(path) // Stat, not Lstat: git follows a symlinked hook, so R11 does too.
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Sprintf("%s hook is missing from the effective hook location %s (gate inactive on this machine)",
			name, clipPath(hooksDir))
	}
	if generated {
		if info.Mode().Perm()&execBits == 0 {
			return notExecutable(name, path)
		}
		return ""
	}
	//nolint:gosec // hooksDir/name is the repo's own hook path, not user input
	content, err := os.ReadFile(path)
	if err != nil || !hookReferences(content, name) {
		return fmt.Sprintf("%s hook does not chain .selftracked/hooks/%s (gate inactive on this machine)", name, name)
	}
	// The chaining clause carries the SAME mode condition as the first
	// (rev 3.69): a wrapper git will not run chains nothing, whatever it
	// says. Tested after the textual match because the amendment attaches
	// the mode warning to a file that DOES reference its counterpart — a
	// file that references nothing is reported as unchained, which is the
	// more informative of the two verdicts.
	if info.Mode().Perm()&execBits == 0 {
		return notExecutable(name, path)
	}
	return ""
}

// notExecutable is the mode warning BOTH R11 clauses share: a hook file git
// will not run leaves the gate inactive on this machine, and which clause
// admitted the file changes nothing about that. One sentence, one call site
// per clause, so the two halves cannot drift into wording that reads as two
// different conditions (amendment `chaining-clause-requires-executability`).
func notExecutable(name, path string) string {
	return fmt.Sprintf("%s hook at %s is not executable, so git will not run it (gate inactive on this machine)",
		name, clipPath(path))
}

// clipPath bounds a path echoed into a finding to pathClip runes, keeping
// the TAIL. A path's identifying part is its end — which directory, which
// hook — while its head is the machine's temp or checkout prefix, so a
// head-clipped hook path would spend the whole budget saying nothing.
func clipPath(p string) string {
	runes := []rune(p)
	if len(runes) <= pathClip {
		return p
	}
	return "…" + string(runes[len(runes)-pathClip:])
}

// hookReferences reports whether content chains the .selftracked/hooks/
// counterpart named `name`. A reference counts only OUTSIDE a comment:
// everything from the first '#' on a line is stripped before the match, so
// a whole-line `#` comment and a trailing `# ...` comment both fail to
// match — false silence is this rule's fail-open direction, so a commented
// mention must not read as a live chain (§7). Accepted, documented residual
// (INV-309): a quoted '#' inside a live string BEFORE the real reference
// defeats the naive strip — "best-effort textual detection" is the ceiling.
func hookReferences(content []byte, name string) bool {
	target := instanceDir + "/hooks/" + name
	for line := range strings.SplitSeq(string(content), "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		if strings.Contains(line, target) {
			return true
		}
	}
	return false
}

// effectiveHooksDir returns the directory git actually runs hooks from:
// core.hooksPath when set, else <git-dir>/hooks. A missing core.hooksPath
// key makes `git config --get` exit non-zero — that is the unset case, not
// an error.
//
// A RELATIVE core.hooksPath is resolved against the repository root, never
// against the process working directory: git runs hooks from the top of the
// work tree (githooks(5)'s DESCRIPTION, which core.hooksPath's own
// documentation defers to for relative values), so a value correct from the
// root is correct however deep verify runs — and one that merely looks
// right from the tracker's own directory is not the directory git will use.
// Confirmed empirically: `core.hooksPath sub/hooks` runs sub/hooks/pre-commit
// for a commit made in sub/, and `core.hooksPath hooks` does not (git 2.54).
func effectiveHooksDir(ctx context.Context, base string) (string, error) {
	hp := configuredHooksPath(ctx, base)
	switch {
	case hp == "":
		gitDir, err := gitDirOf(ctx, base)
		if err != nil {
			return "", err
		}
		return filepath.Join(gitDir, "hooks"), nil
	case filepath.IsAbs(hp):
		return hp, nil
	}
	root, err := hooksResolutionRoot(ctx, base)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, hp), nil
}

// configuredHooksPath is core.hooksPath as git reports it, or "" when the
// key is unset — a missing key makes `git config --get` exit non-zero, and
// that is the unset case, not an error.
func configuredHooksPath(ctx context.Context, base string) string {
	// Fixed argv, no shell: base is the repository root, the rest are literals.
	cfg := exec.CommandContext(ctx, "git", "-C", base, "config", "--get", "core.hooksPath") //nolint:gosec // fixed argv
	out, err := cfg.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// hooksResolutionRoot is the base a relative core.hooksPath resolves
// against: the work tree's top level, or — in a repository with no work tree
// — the git directory, which is where git runs hooks from in that case.
func hooksResolutionRoot(ctx context.Context, base string) (string, error) {
	top := exec.CommandContext(ctx, "git", "-C", base, "rev-parse", "--show-toplevel") //nolint:gosec // fixed argv
	if out, err := top.Output(); err == nil {
		if root := strings.TrimSpace(string(out)); root != "" {
			return root, nil
		}
	}
	return gitDirOf(ctx, base)
}

// gitDirOf returns the repository's git directory as an absolute-from-base
// path, or R11's precondition error when base is in no repository at all.
// That error is the one R11 shares with R5 (§6.1's environment class): the
// run aborts rather than reporting a per-rule advisory.
func gitDirOf(ctx context.Context, base string) (string, error) {
	gitDirCmd := exec.CommandContext(ctx, "git", "-C", base, "rev-parse", "--git-dir") //nolint:gosec // fixed argv
	out, err := gitDirCmd.Output()
	if err != nil {
		return "", fmt.Errorf("verify R11: %s is not a git repository: %w", base, err)
	}
	gitDir := strings.TrimSpace(string(out))
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(base, gitDir)
	}
	return gitDir, nil
}

// samePath reports whether a and b are the same EXISTING directory, by their
// real (symlink-resolved, absolute) form. A path that does not resolve is
// never "the same" as anything: the lexical fallback this function used to
// take when either side did not exist is the fail-open hole a dangling
// core.hooksPath walked through, and rev 3.48 closes it ("never matching the
// path string"). Both sides are made absolute first — one comes from git and
// one from the tracker's own directory, and a relative form on either side
// would otherwise compare unequal to an equal absolute one.
func samePath(a, b string) bool {
	ra, ok := realPath(a)
	if !ok {
		return false
	}
	rb, ok := realPath(b)
	if !ok {
		return false
	}
	return ra == rb
}

// realPath is p made absolute and symlink-resolved; ok is false when it does
// not resolve — it does not exist, or it cannot be read.
func realPath(p string) (string, bool) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", false
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", false
	}
	return resolved, true
}
