package verify

import (
	"os"
	"strings"
	"testing"
)

// TestTheAdoptionSkillSpellsEveryInstructionHome ties R18's instruction-host
// homes to the adoption skill's stage 6, which writes them (task #319,
// extended from #459's test): the homes are spelled in this package and in
// the skill's text, and an edit to one alone would leave R18 judging a file
// the skill no longer writes. Every home R18 reads must appear in stage 6,
// and every `adopt.instruction_host` value naming a file must be recorded
// there.
func TestTheAdoptionSkillSpellsEveryInstructionHome(t *testing.T) {
	body, err := os.ReadFile("../../plugin/skills/init-tracker/SKILL.md")
	if err != nil {
		t.Fatalf("the adoption skill is unreadable: %v", err)
	}
	_, after, ok := strings.Cut(string(body), "\n## Stage 6")
	if !ok {
		t.Fatal("the adoption skill has no stage 6")
	}
	stage6, _, _ := strings.Cut(after, "\n## Stage 7")
	for value, home := range instructionHostFiles {
		homes := append([]string{home}, instructionHostAlternates[value]...)
		for _, h := range homes {
			if !strings.Contains(stage6, "`"+h+"`") {
				t.Errorf("stage 6 does not spell the home `%s` R18 reads for %s", h, value)
			}
		}
		if !strings.Contains(stage6, value) {
			t.Errorf("stage 6 does not record the value %s", value)
		}
	}
}
