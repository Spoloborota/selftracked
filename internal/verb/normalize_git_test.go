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

// TestNormalizeGitYearBound is the git leg's half of the amendment
// the-timestamp-form-is-judged-in-every-column-that-holds-it. `normalizeGit`
// re-renders `t.UTC()`, and a valid RFC3339 author date can cross the
// four-digit year boundary canonTime can express — `9999-12-31T23:00:00-05:00`
// renders year 10000, `0000-01-01T00:30:00+01:00` year -1 — which would seat a
// value in `worklog.date` that §7's R17 now reds and no verb should be able to
// write. Out of range the leg is DISQUALIFIED, and the assertion is the same
// pair the test above makes: an error, and NOT a `*cli.CodedError`, because the
// bound must not smuggle a §6.1 classification into an error no caller
// surfaces.
//
// The in-range neighbours are asserted too: a bound tested only on its refusing
// side is indistinguishable from one that refuses everything.
func TestNormalizeGitYearBound(t *testing.T) {
	t.Parallel()

	for name, in := range map[string]string{
		"a UTC conversion past year 9999":   "9999-12-31T23:00:00-05:00",
		"a UTC conversion before year 0000": "0000-01-01T00:30:00+01:00",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := normalizeGit(in)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "unparseable git author date")
			var coded *cli.CodedError
			assert.NotErrorAs(t, err, &coded,
				"the year bound must not add a §6.1 exit classification no caller can surface")
		})
	}

	for name, tc := range map[string]struct{ in, want string }{
		"the high end, still inside the range": {
			in: "9999-12-31T23:00:00+05:00", want: "9999-12-31T18:00:00Z",
		},
		"the low end, still inside the range": {
			in: "0000-01-01T00:30:00-01:00", want: "0000-01-01T01:30:00Z",
		},
		"an ordinary offset date": {
			in: "2026-08-29T12:00:00+02:00", want: "2026-08-29T10:00:00Z",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := normalizeGit(tc.in)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
