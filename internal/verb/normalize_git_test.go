package verb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// TestNormalizeGitErrorCarriesNoRefusalClass is item 10 of TC-REG-06 (task
// #98). `normalizeGit` used to build its unparseable-date error with
// `refuse`, which is the §6.1 REFUSAL constructor: a code, a message and
// exit 1. No caller ever surfaces it — `authorDate` turns the error into
// ok=false and `firstCommitDate` skips the line — so the classification
// promised an exit this path cannot produce, and the promise was the defect.
// The message stays what it was; only the false class is gone.
func TestNormalizeGitErrorCarriesNoRefusalClass(t *testing.T) {
	t.Parallel()

	_, err := normalizeGit("not an author date")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unparseable git author date")

	var coded *cli.CodedError
	assert.NotErrorAs(t, err, &coded,
		"an error no caller can surface must not carry a §6.1 exit classification")
}
