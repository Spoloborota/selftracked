package surface_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
	assert.Contains(t, inst.MustRun("prime").Stdout,
		"committed at HEAD@{1}, so strk load --force loses nothing — run it, then re-run strk prime")

	inst.MustRun("load", "--force")
	diverged, _ = primeSafeLoad(t, inst)
	assert.False(t, diverged, "the named recovery ends the divergence")
}

// TestASafeLoadOfADumpLoadRefusesNamesTheRepairFirst: the database is
// committed at HEAD, but the tracked dump is one `load` refuses, as a
// conflicted merge leaves it, so neither the refusal nor the digest says to
// run the load before the file is repaired.
func TestASafeLoadOfADumpLoadRefusesNamesTheRepairFirst(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "commit", "--quiet", "-m", "tracker")
	const dumpPath = ".selftracked/dump.sql"
	committed, err := os.ReadFile(filepath.Join(inst.Dir, dumpPath))
	require.NoError(t, err)
	inst.WriteFile(dumpPath, string(committed)+"<<<<<<< ours\n")

	diverged, ref := primeSafeLoad(t, inst)
	require.True(t, diverged)
	assert.Equal(t, "HEAD", ref, "the field names the ref whatever the tracked dump holds")
	require.Equal(t, 2, inst.Run("load", "--force").Code, "the premise: load refuses this dump")

	r := inst.Run("create", "--title", "blocked")
	require.Equal(t, 1, r.Code)
	for _, text := range []string{r.Stderr, inst.MustRun("prime").Stdout} {
		assert.Contains(t, text, "committed at HEAD, but strk load would refuse the tracked dump as it stands")
		assert.NotContains(t, text, "run it")
	}

	gitIn(t, inst.Dir, "checkout", "HEAD", "--", dumpPath)
	inst.MustRun("load", "--force")
	inst.MustRun("create", "--title", "after the repair")
}

// TestTheSafeLoadFindsHeadWithOneReflogEntry: a repository with a single
// commit has no HEAD@{1}, and asking git for it must not cost the answer that
// HEAD gives.
func TestTheSafeLoadFindsHeadWithOneReflogEntry(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	// The scratch repository already has a commit; the tracker needs one whose
	// only commit is its own.
	require.NoError(t, os.RemoveAll(filepath.Join(inst.Dir, ".git")))
	gitIn(t, inst.Dir, "init", "--quiet")
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "-c", "user.email=scratch@example.invalid", "-c", "user.name=scratch",
		"-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "only")
	require.Len(t, strings.Split(gitIn(t, inst.Dir, "reflog"), "\n"), 1)

	const dumpPath = ".selftracked/dump.sql"
	committed, err := os.ReadFile(filepath.Join(inst.Dir, dumpPath))
	require.NoError(t, err)
	inst.WriteFile(dumpPath, string(committed)+"-- edited\n")

	diverged, ref := primeSafeLoad(t, inst)
	require.True(t, diverged)
	assert.Equal(t, "HEAD", ref)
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

// TestAWriteOnlyTheStashHoldsNamesNoSafeLoad: a stash can be dropped, so a
// write whose only copy is there is not one `load --force` can be said to
// keep.
func TestAWriteOnlyTheStashHoldsNamesNoSafeLoad(t *testing.T) {
	inst := scratch.New(t)
	inst.Init()
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "commit", "--quiet", "-m", "tracker")
	inst.MustRun("create", "--title", "stashed task")
	gitIn(t, inst.Dir, "stash", "push", "--quiet")
	require.Contains(t, gitIn(t, inst.Dir, "show", "refs/stash:.selftracked/dump.sql"), "stashed task",
		"the premise: the stash holds the write")

	diverged, ref := primeSafeLoad(t, inst)
	require.True(t, diverged, "the stash moved the dump under the database")
	assert.Empty(t, ref, "refs/stash is never a candidate")
}

// TestTheSafeLoadNamesEachKindOfRef: in each case the named ref is the only
// candidate whose dump is this database's. The write is committed on a
// detached HEAD, so no branch holds it unless the case makes one.
func TestTheSafeLoadNamesEachKindOfRef(t *testing.T) {
	const head = "HEAD"
	for _, want := range []string{head, "refs/heads/kept", "refs/remotes/origin/kept", "refs/tags/kept"} {
		t.Run(want, func(t *testing.T) {
			inst := scratch.New(t)
			inst.Init()
			gitIn(t, inst.Dir, "add", "-A")
			gitIn(t, inst.Dir, "commit", "--quiet", "-m", "tracker")
			main := gitIn(t, inst.Dir, "symbolic-ref", "--short", head)
			gitIn(t, inst.Dir, "checkout", "--quiet", "--detach")
			inst.MustRun("create", "--title", "kept task")
			gitIn(t, inst.Dir, "add", "-A")
			gitIn(t, inst.Dir, "commit", "--quiet", "-m", "kept write")

			if want == head {
				const dumpPath = ".selftracked/dump.sql"
				committed, err := os.ReadFile(filepath.Join(inst.Dir, dumpPath))
				require.NoError(t, err)
				inst.WriteFile(dumpPath, string(committed)+"-- edited\n")
			} else {
				gitIn(t, inst.Dir, "update-ref", want, head)
				gitIn(t, inst.Dir, "checkout", "--quiet", main)
				// A second move of HEAD, so that HEAD@{1} is not the kept write.
				gitIn(t, inst.Dir, "checkout", "--quiet", "--detach")
			}

			diverged, ref := primeSafeLoad(t, inst)
			require.True(t, diverged)
			assert.Equal(t, want, ref)
		})
	}
}

// TestTheSafeLoadIsFoundFromASubdirectoryTracker: git names a path from the
// repository's root, so a tracker below it is looked up under its prefix.
func TestTheSafeLoadIsFoundFromASubdirectoryTracker(t *testing.T) {
	inst := scratch.New(t)
	inst.Mkdir("sub")
	t.Chdir(filepath.Join(inst.Dir, "sub"))
	inst.Init()
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "commit", "--quiet", "-m", "tracker")
	main := gitIn(t, inst.Dir, "symbolic-ref", "--short", "HEAD")
	gitIn(t, inst.Dir, "checkout", "--quiet", "-b", "side")
	inst.MustRun("create", "--title", "side task")
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "commit", "--quiet", "-m", "side write")
	gitIn(t, inst.Dir, "checkout", "--quiet", main)

	diverged, ref := primeSafeLoad(t, inst)
	require.True(t, diverged, "the checkout moved the dump under the database")
	assert.Equal(t, "HEAD@{1}", ref)
}
