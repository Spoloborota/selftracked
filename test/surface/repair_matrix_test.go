package surface_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/schema"
	"github.com/Spoloborota/selftracked/test/scratch"
)

// TestEveryDamagedStateNamesARepairThatEndsGreen is task #454's repair
// matrix: for each damaged-instance state — the database present, absent,
// empty or not a database, crossed with the tracked dump valid, absent or
// damaged five ways, plus a removed STATE.md and the divergence a pull
// leaves — every refusal on the way names a repair, and following the
// repairs ends in a green `verify`. A repair that is git's is run with git
// in the scratch repository. It replaces the point fixes of the refusal
// messages the risk documents of 2026-10-03 measured one state at a time.
func TestEveryDamagedStateNamesARepairThatEndsGreen(t *testing.T) {
	// Each database state carries the exit code `verify` must refuse with
	// when the dump is valid; a damaged dump beside a present database is
	// R1's exit 1.
	databases := map[string]struct {
		damage func(t *testing.T, dir string)
		code   int
	}{
		"present": {func(*testing.T, string) {}, 0},
		"absent": {func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.Remove(filepath.Join(dir, ".selftracked", "db.sqlite")))
		}, 1},
		"empty": {func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.WriteFile(filepath.Join(dir, ".selftracked", "db.sqlite"), nil, 0o600))
		}, 2},
		"not-a-database": {func(t *testing.T, dir string) {
			t.Helper()
			require.NoError(t, os.WriteFile(filepath.Join(dir, ".selftracked", "db.sqlite"),
				[]byte("these bytes are no database"), 0o600))
		}, 2},
	}
	dumps := map[string]func(text string) (string, bool){
		"valid":       func(text string) (string, bool) { return text, true },
		"absent":      func(string) (string, bool) { return "", false },
		"emptied":     func(string) (string, bool) { return "", true },
		"no-header":   func(text string) (string, bool) { _, body, _ := strings.Cut(text, "\n"); return body, true },
		"cut-short":   func(text string) (string, bool) { return text[:len(text)/2], true },
		"body-edited": func(text string) (string, bool) { return strings.Replace(text, "'seed task'", "'edited'", 1), true },
		"digest-edited": func(text string) (string, bool) {
			i := strings.Index(text, "body_sha256=")
			return text[:i+12] + "0000" + text[i+16:], true
		},
	}
	for dbName, db := range databases {
		for dumpName, damageDump := range dumps {
			t.Run(dbName+"/"+dumpName, func(t *testing.T) {
				inst := committedTracker(t)
				damage(t, inst, damageDump)
				db.damage(t, inst.Dir)
				want := db.code
				if dbName == "present" && dumpName != "valid" {
					want = 1
				}
				trail := followRepairs(t, inst, want, "verify")
				// Without a usable database only the committed dump holds
				// the state, so a damaged dump must be restored by git.
				if dbName != "present" && dumpName != "valid" && dumpName != "absent" {
					require.Contains(t, trail, gitRestore, "the restore from git ends this row")
				}
			})
		}
	}
	t.Run("newer-schema-header", func(t *testing.T) {
		inst := committedTracker(t)
		damage(t, inst, func(text string) (string, bool) {
			current := "schema_version=" + strconv.Itoa(schema.Version)
			require.Contains(t, text, current, "the committed dump does not carry this binary's version")
			return strings.Replace(text, current, "schema_version=99", 1), true
		})
		r := inst.Run("verify")
		require.Equal(t, 2, r.Code)
		require.Contains(t, r.Stdout+r.Stderr, "upgrade strk",
			"the repair is an upgrade, which no test can perform: the row asserts it is named")
	})
	t.Run("state-file-absent", func(t *testing.T) {
		inst := committedTracker(t)
		require.NoError(t, os.Remove(filepath.Join(inst.Dir, ".selftracked", "STATE.md")))
		followRepairs(t, inst, 1, "verify")
	})
	t.Run("divergence/an-uncommitted-write-then-a-checkout", func(t *testing.T) {
		followRepairs(t, divergedByCheckout(t, false), 1, "create", "--title", "probe")
	})
	t.Run("divergence/a-committed-write-then-a-checkout", func(t *testing.T) {
		followRepairs(t, divergedByCheckout(t, true), 1, "create", "--title", "probe")
	})
	// The owner's ruling of 2026-10-04: the divergence recipe offers
	// `load --force` whether or not the dump loads, so a divergence over a
	// damaged dump must still walk to green from the write verb's refusal.
	t.Run("divergence/an-uncommitted-write-over-a-damaged-dump", func(t *testing.T) {
		inst := divergedByCheckout(t, false)
		damage(t, inst, func(text string) (string, bool) { return text[:len(text)/2], true })
		followRepairs(t, inst, 1, "create", "--title", "probe")
	})
}

// damage rewrites, or removes, the tracked dump.
func damage(t *testing.T, inst *scratch.Instance, how func(string) (string, bool)) {
	t.Helper()
	path := filepath.Join(inst.Dir, ".selftracked", "dump.sql")
	text, err := os.ReadFile(path)
	require.NoError(t, err)
	damaged, keep := how(string(text))
	if keep {
		require.NoError(t, os.WriteFile(path, []byte(damaged), 0o600))
		return
	}
	require.NoError(t, os.Remove(path))
}

// committedTracker is a tracker with one task whose pair is committed, so
// git can restore the dump.
func committedTracker(t *testing.T) *scratch.Instance {
	t.Helper()
	inst := scratch.New(t)
	inst.Init()
	inst.MustRun("create", "--title", "seed task")
	gitIn(t, inst.Dir, "add", "-A")
	gitIn(t, inst.Dir, "commit", "--quiet", "-m", "tracker")

	return inst
}

// repair is one recovery a refusal can name: the phrase that names it and
// the step that performs it.
type repair struct {
	phrase string
	run    func(t *testing.T, inst *scratch.Instance) scratch.Result
}

func strkStep(args ...string) func(*testing.T, *scratch.Instance) scratch.Result {
	return func(_ *testing.T, inst *scratch.Instance) scratch.Result { return inst.Run(args...) }
}

// repairs lists every recovery the refusals name, each with its phrase.
// gitRestore is the phrase naming git's repair of a damaged dump.
const gitRestore = "git checkout HEAD -- .selftracked/dump.sql"

var repairs = []repair{
	{gitRestore, func(t *testing.T, inst *scratch.Instance) scratch.Result {
		t.Helper()
		gitIn(t, inst.Dir, "checkout", "HEAD", "--", ".selftracked/dump.sql")
		return scratch.Result{}
	}},
	{"run strk load --force", strkStep("load", "--force")},
	{"strk load --force", strkStep("load", "--force")},
	{"run strk load", strkStep("load")},
	{"run strk dump", strkStep("dump")},
	{"strk dump", strkStep("dump")},
	{"run strk state", strkStep("state")},
	{"remove the file and run strk init", func(t *testing.T, inst *scratch.Instance) scratch.Result {
		t.Helper()
		require.NoError(t, os.Remove(filepath.Join(inst.Dir, ".selftracked", "db.sqlite")))
		return inst.Run("init")
	}},
	{"run strk init", strkStep("init")},
}

// followRepairs runs the first command and requires it to exit with want
// (0 ends the walk at once). While the state is red, every refusal met —
// the first command's, `verify`'s, and each repair's own — must exit 1 or 2
// and name a repair not yet taken; the first named, in the order the
// message names them, is taken. A repair that succeeds counts as progress
// and frees the others to be taken again. The walk is bounded: a cycle of
// messages that point at one another is the failure the matrix exists to
// catch. It returns the repairs taken, in order.
func followRepairs(t *testing.T, inst *scratch.Instance, want int, first ...string) []string {
	t.Helper()
	taken := map[string]bool{}
	var trail []string
	r := inst.Run(first...)
	require.Equalf(t, want, r.Code, "%v: %s", first, r.Stdout+r.Stderr)
	for range 8 {
		if r.Code == 0 {
			if first[0] == "verify" || len(trail) > 0 {
				if v := inst.Run("verify"); v.Code == 0 {
					return trail
				}
			}
		}
		requireRefusal(t, r)
		next := firstNamedRepair(r.Stdout+r.Stderr, taken)
		require.NotNilf(t, next, "the refusal names no repair not yet taken: %s\ntrail: %v", r.Stdout+r.Stderr, trail)
		for next != nil {
			taken[next.phrase] = true
			trail = append(trail, next.phrase)
			out := next.run(t, inst)
			if out.Code == 0 {
				clear(taken)

				break
			}
			requireRefusal(t, out)
			next = firstNamedRepair(out.Stdout+out.Stderr, taken)
			require.NotNilf(t, next, "a repair's refusal names no repair not yet taken: %s\ntrail: %v",
				out.Stdout+out.Stderr, trail)
		}
		r = inst.Run("verify")
	}
	t.Fatalf("the repairs named did not end in a green verify; trail: %v", trail)

	return nil
}

// requireRefusal holds a red outcome to §6.1's two refusal exits.
func requireRefusal(t *testing.T, r scratch.Result) {
	t.Helper()
	require.Containsf(t, []int{1, 2}, r.Code, "a refusal exits 1 or 2: %s", r.Stdout+r.Stderr)
}

func firstNamedRepair(msg string, taken map[string]bool) *repair {
	best, at := -1, len(msg)
	for i, rp := range repairs {
		if taken[rp.phrase] {
			continue
		}
		if j := firstUncovered(msg, rp.phrase); j >= 0 && j < at {
			best, at = i, j
		}
	}
	if best < 0 {
		return nil
	}
	return &repairs[best]
}

// firstUncovered is the first index of phrase in msg that lies inside no
// longer listed phrase — "run strk load" inside "run strk load --force" names
// the forced load, not the plain one.
func firstUncovered(msg, phrase string) int {
	for from := 0; ; {
		j := strings.Index(msg[from:], phrase)
		if j < 0 {
			return -1
		}
		j += from
		if !covered(msg, phrase, j) {
			return j
		}
		from = j + 1
	}
}

func covered(msg, phrase string, j int) bool {
	for _, rp := range repairs {
		if len(rp.phrase) <= len(phrase) || !strings.Contains(rp.phrase, phrase) {
			continue
		}
		for k := max(0, j+len(phrase)-len(rp.phrase)); k <= j; k++ {
			if strings.HasPrefix(msg[k:], rp.phrase) {
				return true
			}
		}
	}
	return false
}
