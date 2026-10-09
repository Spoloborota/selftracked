package migrate

import (
	"context"

	"github.com/Spoloborota/selftracked/internal/cli"
)

// CLIGate is the dispatcher's version-gate hook (§6.1: every verb begins
// with the gate, before the §8.4 divergence check). It selects the
// per-verb mode and runs the gate on the working directory's instance.
// An older schema is refused here for every verb but `migrate`, whose
// gate is comparison (i) alone: its body runs the migrating gate itself
// and reports what it did (amendment a-schema-bump-is-an-explicit-act).
func CLIGate(_ *cli.Env, verbName string) error {
	var mode Mode
	switch verbName {
	case "prime":
		// prime reports a newer-than-binary dump non-fatally in healthy
		// JSON (dump_requires_newer_binary, §8.6/§11.1) instead of dying
		// into the SessionStart fallback chain's uninformative loop.
		mode.SkipNewerRefusal = true
	case "migrate":
		// migrate's body runs the gate in Migrate mode and reports the
		// outcome; here it is gated by comparison (i) alone, as load is.
		mode.SkipMigration = true
	case "load":
		// load replaces the database from the tracked dump: comparison
		// (i) still guards it, the migration arm would rebuild a thing
		// load is about to discard.
		mode.SkipMigration = true
	case "telemetry":
		// telemetry takes load's mode, every sub included (amendment
		// the-telemetry-verb-never-migrates): none of its subs opens the
		// database, so comparison (ii) has no subject. Comparison (i) still
		// refuses a newer dump.
		mode.SkipMigration = true
	case "uninstall":
		// The verb of leaving runs neither comparison (amendment
		// exit-has-a-verb-and-the-trail-keeps-a-prefix): it opens no
		// database, and a tracked dump newer than this binary must not
		// stop a clone from leaving.
		mode.SkipMigration = true
		mode.SkipNewerRefusal = true
	}
	_, err := Gate(context.Background(), DefaultDir, mode)
	return err
}
