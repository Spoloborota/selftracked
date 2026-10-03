package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

// The texts the pre-plugin scaffold generated ship in the plugin now
// (amendment `the-tracker-arrives-as-a-plugin`), so the content assertions
// of this package read them there. Paths are relative to this package's
// directory; the plugin tree is the one `scripts/check-plugin.sh` gates.
const (
	pluginDir           = "../../plugin"
	pluginContract      = "skills/selftracked/references/PROMPT.md"
	pluginSkill         = "skills/selftracked/SKILL.md"
	pluginAdoptionSkill = "skills/init-tracker/SKILL.md"
	pluginSettings      = "skills/init-tracker/settings-fragment.json"
	pluginLayout        = "skills/init-tracker/references/layout"
	pluginRule          = "hooks/rule.txt"
)

// pluginText reads one of the plugin's texts, failing the test when the
// file is not there: a path moved inside the plugin must fail here by
// name, not pass on an empty string.
func pluginText(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(pluginDir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("the plugin's %s is unreadable: %v", rel, err)
	}
	return string(b)
}
