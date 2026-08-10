// Package scratch builds a throwaway selftracked instance and drives the
// SHIPPED verb catalog against it in process.
//
// It exists because several suites need the same three facts and none of
// them is a one-liner: the process working directory is the tracker's
// location (every verb resolves `.selftracked` relatively), the dispatcher's
// version gate must be wired exactly as `cmd/selftracked` wires it, and
// `stale` needs a real git repository with a commit behind it. Duplicating
// that setup per suite is how two harnesses start disagreeing about what a
// fresh tracker is.
//
// It lives under test/ rather than internal/ for the reason
// test/expectfail does: it imports "testing" and exists only for tests.
package scratch

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/migrate"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verb"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// dirMode matches the repository's convention for scratch directories.
const dirMode = 0o750

// fileMode is owner-only, the permission a throwaway fixture file wants.
const fileMode = 0o600

// Result is one invocation's observable outcome: the §6.1 exit code and the
// two streams, kept apart because the contract is about which stream carried
// what.
type Result struct {
	Code   int
	Stdout string
	Stderr string
}

// Instance is a scratch tracker plus the registry the CLI dispatches
// against. The zero value is not usable; New builds one.
type Instance struct {
	Dir string

	t   *testing.T
	reg *cli.Registry
}

// New chdirs the test into a fresh temp directory holding an initialised git
// repository with one commit, wires the version gate, and builds the shipped
// catalog. It deliberately does NOT run `init`: the sweep suite drives that
// verb itself, and a helper that had already run it would hide the one
// invocation under test.
func New(t *testing.T) *Instance {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)
	seedGitRepo(t, dir)
	cli.VersionGate = migrate.CLIGate

	return &Instance{Dir: dir, t: t, reg: catalog(t)}
}

// Init is the usual first move: `selftracked init`, required to exit 0.
func (i *Instance) Init() {
	i.t.Helper()
	i.MustRun("init")
}

// Run dispatches one invocation and returns its outcome without judging it.
func (i *Instance) Run(args ...string) Result {
	i.t.Helper()

	var out, errb bytes.Buffer
	e := &cli.Env{Stdout: &out, Stderr: &errb}
	code := cli.Run(i.reg, e, args)

	return Result{Code: code, Stdout: out.String(), Stderr: errb.String()}
}

// MustRun dispatches one invocation and fails the test unless it exits 0.
func (i *Instance) MustRun(args ...string) Result {
	i.t.Helper()

	r := i.Run(args...)
	require.Equalf(i.t, 0, r.Code, "%v: exit %d, stderr %s", args, r.Code, r.Stderr)

	return r
}

// Registry exposes the catalog for suites that walk it.
func (i *Instance) Registry() *cli.Registry { return i.reg }

// Mkdir creates a directory under the instance, slash-separated.
func (i *Instance) Mkdir(rel string) {
	i.t.Helper()
	require.NoError(i.t, os.MkdirAll(filepath.Join(i.Dir, filepath.FromSlash(rel)), dirMode))
}

// WriteFile drops a fixture file under the instance, slash-separated.
func (i *Instance) WriteFile(rel, content string) {
	i.t.Helper()

	path := filepath.Join(i.Dir, filepath.FromSlash(rel))
	require.NoError(i.t, os.MkdirAll(filepath.Dir(path), dirMode))
	require.NoError(i.t, os.WriteFile(path, []byte(content), fileMode))
}

// Catalog builds the shipped registry exactly as cmd/selftracked does: a
// suite must meet the verbs a caller meets, never a fixture set. It is
// exported for the suites that cannot use Instance because they are not
// driven by a *testing.T — the property suite builds one tracker per
// GENERATED scenario, outside any single test's TempDir/Chdir lifetime, and
// a second copy of this list is how two harnesses start disagreeing about
// what the catalog is.
func Catalog() (*cli.Registry, error) {
	r := &cli.Registry{}
	base := []cli.Verb{dump.Verb(), load.Verb(), verify.Verb(), scaffold.Verb()}
	all := make([]cli.Verb, 0, len(base)+len(verb.Verbs()))
	all = append(all, base...)
	all = append(all, verb.Verbs()...)
	for _, v := range all {
		if err := r.Register(v); err != nil {
			return nil, err //nolint:wrapcheck // the registry's own error is the whole diagnosis
		}
	}

	return r, nil
}

// catalog is Catalog with the *testing.T assertion the Instance API uses.
func catalog(t *testing.T) *cli.Registry {
	t.Helper()

	r, err := Catalog()
	require.NoError(t, err)

	return r
}

// SeedGitRepo gives a scratch directory the git facts the tracker's rules
// need: a repository with one commit, so `git diff --name-only HEAD`
// resolves for `stale` and R5 can resolve a cited sha. Signing is switched
// off explicitly — the machine running the suite may sign by default, and a
// scratch commit must not need a key. Exported for the same reason Catalog
// is; it returns the head sha, which is the one revision a generated
// worklog row can cite and have R5 resolve.
func SeedGitRepo(dir string) (string, error) {
	const config = "config"
	for _, argv := range [][]string{
		{"init", "--quiet"},
		{config, "user.email", "scratch@example.invalid"},
		{config, "user.name", "scratch"},
		{config, "commit.gpgsign", "false"},
		{"commit", "--allow-empty", "--quiet", "-m", "root"},
	} {
		cmd := exec.Command("git", argv...) //nolint:gosec,noctx // fixed argv, no user input
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("git %v: %w: %s", argv, err, out)
		}
	}
	head := exec.Command("git", "rev-parse", "HEAD") //nolint:noctx // fixed argv, no user input
	head.Dir = dir
	out, err := head.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// seedGitRepo is SeedGitRepo with the *testing.T assertion the Instance API
// uses; the sha is unused there.
func seedGitRepo(t *testing.T, dir string) {
	t.Helper()

	_, err := SeedGitRepo(dir)
	require.NoError(t, err)
}
