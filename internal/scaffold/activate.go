package scaffold

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// trustNote is the one-line disclosure §9 attaches to both activation forms:
// tracked hooks run code on the committer's machine (INV-419, INV-488).
const trustNote = "(repo-tracked hooks execute on your machine — enable only on repos you trust.)"

// hookActivation returns the per-machine advice init prints after
// scaffolding (§9). The takeover command prints on exactly one state:
// `core.hooksPath` unset AND the incumbent hook location empty. On either
// disjunct — a set `core.hooksPath`, or an incumbent location holding any
// hook git would dispatch — printing the takeover would silently disable
// the host project's gates, so init prints a chaining recipe instead
// (INV-419–424). Advice only — a git failure degrades to the safe takeover
// text rather than erroring init.
func hookActivation(ctx context.Context, root string) string {
	hooksPath := gitHooksPath(ctx, root)
	incumbent := hooksPath
	if incumbent == "" {
		incumbent = gitDefaultHooksDir(ctx, root)
	} else if !filepath.IsAbs(incumbent) {
		incumbent = filepath.Join(root, incumbent)
	}
	// A set hooksPath, or a non-empty incumbent location, means takeover
	// would clobber an existing gate — chain instead (INV-420).
	if hooksPath != "" || hasIncumbentHook(incumbent) {
		return chainingRecipe(incumbent)
	}
	return takeoverAdvice()
}

// gitDefaultHooksDir resolves the .git/hooks directory the way git does —
// by asking git for the git-dir rather than assuming `<root>/.git/hooks`, so
// an init run from a subdirectory (or against a worktree, or a `.git` file)
// still finds the real incumbent hooks (mirrors verify R11's resolution). A
// git failure falls back to the conventional path.
func gitDefaultHooksDir(ctx context.Context, root string) string {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--git-dir") //nolint:gosec // fixed argv
	out, err := cmd.Output()
	if err != nil {
		return filepath.Join(root, ".git", "hooks")
	}
	gitDir := strings.TrimSpace(string(out))
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(root, gitDir)
	}
	return filepath.Join(gitDir, "hooks")
}

// takeoverAdvice is the clean-repo path (INV-419).
func takeoverAdvice() string {
	return "To activate the selftracked gate on this machine:\n" +
		"    git config core.hooksPath .selftracked/hooks\n" +
		trustNote
}

// chainingRecipe covers both hooks (INV-421): the incumbent pre-commit
// invokes ours with the exit status propagated (INV-422 — without `|| exit $?`
// a RED verify degrades to advisory); the incumbent post-commit invokes ours
// at its TOP (INV-423 — warn-only, safe first; appended at the bottom an
// early `exit` in the incumbent could skip it). Both must run as
// subprocesses, never `source`d (INV-424 — the scripts `exit` internally and
// would terminate the incumbent hook). Both lines are existence-guarded:
// they live in the HOST's hook and outlive the installation, and after
// abandonment (`.selftracked/` deleted) an unguarded line fails with 127
// and blocks every host commit (amendment
// `chaining-recipe-guards-abandonment`; a non-executable hook counts as
// absent, the semantics git itself applies).
func chainingRecipe(incumbent string) string {
	pre := filepath.Join(incumbent, "pre-commit")
	post := filepath.Join(incumbent, "post-commit")
	return "This repo already runs git hooks; repointing core.hooksPath would disable them.\n" +
		"Chain selftracked instead — add each line as a SUBPROCESS call (never `source`;\n" +
		"the scripts exit internally and would abort your hook):\n" +
		"    in " + pre + " :\n" +
		"        [ ! -x .selftracked/hooks/pre-commit ] || .selftracked/hooks/pre-commit || exit $?\n" +
		"    at the TOP of " + post + " :\n" +
		"        [ ! -x .selftracked/hooks/post-commit ] || .selftracked/hooks/post-commit\n" +
		trustNote
}

// githookNames is the set of hook names git itself dispatches (githooks(5)).
// It is the vocabulary of "the incumbent hook location is non-empty": a
// listing is intersected with it rather than taken whole, because `git init`
// seeds the location with `*.sample` templates git never runs and a stray
// `README` or `.DS_Store` is not a gate either — a bare non-empty test would
// suppress the takeover on every freshly initialized repository.
//
// The set is enumerated rather than probed because git exposes no listing of
// it; a hook name added by a future git is a name this table does not yet
// carry, which errs towards the takeover for that one name only.
var githookNames = map[string]struct{}{
	"applypatch-msg":        {},
	"pre-applypatch":        {},
	"post-applypatch":       {},
	"pre-commit":            {},
	"pre-merge-commit":      {},
	"prepare-commit-msg":    {},
	"commit-msg":            {},
	"post-commit":           {},
	"pre-rebase":            {},
	"post-checkout":         {},
	"post-merge":            {},
	"pre-push":              {},
	"pre-receive":           {},
	"update":                {},
	"proc-receive":          {},
	"post-receive":          {},
	"post-update":           {},
	"reference-transaction": {},
	"push-to-checkout":      {},
	"pre-auto-gc":           {},
	"post-rewrite":          {},
	"sendemail-validate":    {},
	"fsmonitor-watchman":    {},
	"post-index-change":     {},
	"p4-changelist":         {},
	"p4-prepare-changelist": {},
	"p4-post-changelist":    {},
	"p4-pre-submit":         {},
}

// hasIncumbentHook reports whether dir holds any hook git would dispatch.
//
// It covers the whole githooks set, not pre-commit and post-commit alone:
// §9 conditions the takeover on the incumbent location being non-empty, and
// a host repository whose only gate is `commit-msg`, `prepare-commit-msg` or
// `pre-push` was previously told to repoint `core.hooksPath` — advice that
// disables that gate (#121).
//
// Deliberately mode-blind. §9 attaches no executable-bit qualifier to this
// sentence; the `[ ! -x … ]` semantics it does state govern the printed
// chaining guard, not this probe. Suppression is also the fail-safe
// direction: the chaining recipe is correct advice whether or not the
// incumbent currently carries its bit, whereas a wrongly printed takeover
// disables a gate that one `chmod` away is live.
//
// The name is case-folded before the lookup for the same reason. On a
// case-insensitive filesystem — macOS APFS by default, and Windows — git
// opens its hooks by their canonical lower-case path and the OS resolves
// that to a file stored as `Pre-Commit`, so the cased file IS a live gate
// while an exact-string lookup is blind to it. On a case-SENSITIVE
// filesystem the same file is not dispatched by git, so folding suppresses
// a takeover that would have been safe there: the fold over-suppresses in
// that direction, which is the fail-safe one — suppression only downgrades
// the advice to the chaining recipe, and can never disable a gate.
func hasIncumbentHook(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		// A location that does not exist holds no incumbent. Any other
		// failure leaves the question unanswered, and an unanswered
		// question must not print the takeover.
		return !errors.Is(err, fs.ErrNotExist)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if _, ok := githookNames[strings.ToLower(e.Name())]; ok {
			return true
		}
	}
	return false
}

// gitHooksPath returns core.hooksPath, or "" when unset or unavailable.
func gitHooksPath(ctx context.Context, root string) string {
	// Fixed argv, no shell: root is the repo, the rest are literals.
	cmd := exec.CommandContext(ctx, "git", "-C", root, "config", "--get", "core.hooksPath") //nolint:gosec // fixed argv
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
