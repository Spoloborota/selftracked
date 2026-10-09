package scaffold

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestTheAdoptionCommitStagesEveryKeeperInitSeeds ties the adoption skill's
// bookkeeping commit to the roots init seeds (task #459): the skill writes
// the keeper paths out by hand, so a root added to the seed would leave its
// `git add` line stale with every other gate green and every clone red on
// R2. The command must stage each seeded root's keeper and no other keeper
// under the instance, and the prose before it must name each root.
func TestTheAdoptionCommitStagesEveryKeeperInitSeeds(t *testing.T) {
	text := pluginText(t, pluginAdoptionSkill)
	var add string
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(line, "git add ") && strings.Contains(line, RootKeeper) {
			if add != "" {
				t.Fatalf("two keeper-staging git add lines in %s", pluginAdoptionSkill)
			}
			add = line
		}
	}
	if add == "" {
		t.Fatalf("%s carries no git add line staging the keepers", pluginAdoptionSkill)
	}
	staged := regexp.MustCompile(regexp.QuoteMeta(instanceDir)+`/\S*`+regexp.QuoteMeta(RootKeeper)).
		FindAllString(add, -1)
	want := make([]string, 0, len(defaultRoots))
	for _, r := range defaultRoots {
		want = append(want, r.root+"/"+RootKeeper)
		if !strings.Contains(text, "`"+r.root+"/`") {
			t.Errorf("the skill's prose does not name the seeded root `%s/`", r.root)
		}
	}
	slices.Sort(staged)
	slices.Sort(want)
	if !slices.Equal(staged, want) {
		t.Errorf("the adoption commit stages keepers %v; init seeds %v", staged, want)
	}
}
