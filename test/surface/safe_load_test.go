package surface_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/test/scratch"
)

// The safe-load test of §8.4 (amendment `a-divergence-names-the-safe-load`):
// a tracker that diverged because git moved the working tree, while every
// row of the database is in a commit, names `load --force` as the one
// recovery; a database holding a write no commit has keeps the operator's
// choice.

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)

	return strings.TrimSpace(string(out))
}

// divergedByCheckout leaves the tracker on its first branch with the
// database at a second branch's state, as `git checkout` after a write
// on that branch does; committed says whether that write was committed.
func divergedByCheckout(t *testing.T, committed bool) *scratch.Instance {
	t.Helper()
	inst := scratch.New(t)
	inst.Init()
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "commit", "--quiet", "-m", "tracker")
	main := gitIn(t, inst.Dir, "symbolic-ref", "--short", "HEAD")

	gitIn(t, inst.Dir, "checkout", "--quiet", "-b", "side")
	inst.MustRun("create", "--title", "side task")
	if committed {
		gitIn(t, inst.Dir, "add", "-A")
		gitIn(t, inst.Dir, "commit", "--quiet", "-m", "side write")
	}
	gitIn(t, inst.Dir, "checkout", "--quiet", "--force", main)

	return inst
}

func primeSafeLoad(t *testing.T, inst *scratch.Instance) (bool, string) {
	t.Helper()
	r := inst.MustRun("prime", "--json")
	var out struct {
		Diverged bool   `json:"dump_divergence"`
		SafeLoad string `json:"safe_load"`
	}
	require.NoError(t, json.Unmarshal([]byte(r.Stdout), &out))

	return out.Diverged, out.SafeLoad
}

func TestADivergenceWhoseDatabaseIsCommittedNamesTheSafeLoad(t *testing.T) {
	inst := divergedByCheckout(t, true)

	diverged, ref := primeSafeLoad(t, inst)
	require.True(t, diverged, "the checkout moved the dump under the database")
	assert.Equal(t, "HEAD@{1}", ref, "the commit the checkout left holds this database's dump")

	r := inst.Run("create", "--title", "blocked")
	require.Equal(t, 1, r.Code)
	assert.Contains(t, r.Stderr, "everything this database holds is committed at HEAD@{1}")
	assert.Contains(t, r.Stderr, "strk load --force loses nothing")

	inst.MustRun("load", "--force")
	diverged, _ = primeSafeLoad(t, inst)
	assert.False(t, diverged, "the named recovery ends the divergence")
}

func TestADivergenceWithAnUncommittedWriteKeepsTheChoice(t *testing.T) {
	inst := divergedByCheckout(t, false)

	diverged, ref := primeSafeLoad(t, inst)
	require.True(t, diverged)
	assert.Empty(t, ref, "a write no commit holds exists nowhere else")

	r := inst.Run("create", "--title", "blocked")
	require.Equal(t, 1, r.Code)
	assert.NotContains(t, r.Stderr, "loses nothing")
	assert.Contains(t, r.Stderr, "if the local database is the good side")
}
