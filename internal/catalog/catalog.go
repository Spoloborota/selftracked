// Package catalog is the verb set the strk binary installs, held in one
// importable place: cmd/strk registers it, and a test that must drive the
// SHIPPED composition registers the same list instead of restating it, so a
// verb added here cannot escape a guard that walks the catalog.
package catalog

import (
	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/migrate"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verb"
	"github.com/Spoloborota/selftracked/internal/verify"
)

// Verbs returns the catalog, `load`'s converter included.
func Verbs() []cli.Verb {
	// The catalog's verbs register here as their stages build them; a verb
	// absent from this list does not exist — which is the §1 contract, not
	// a gap: an agent never gets a verb that does not fully work.
	base := []cli.Verb{dump.Verb(), load.Verb(verb.ConvertSkipMarker), migrate.Verb(), verify.Verb(), scaffold.Verb()}
	all := make([]cli.Verb, 0, len(base)+len(verb.Verbs()))
	all = append(all, base...)
	all = append(all, verb.Verbs()...)

	return all
}
