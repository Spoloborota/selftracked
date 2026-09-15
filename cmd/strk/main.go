// Command strk is the CLI: one binary, a closed verb set, --json
// everywhere. There is no alias and no compatibility binary — strk is the
// only executable the selftracked project builds.
package main

import (
	"fmt"
	"os"

	"github.com/Spoloborota/selftracked/internal/cli"
	"github.com/Spoloborota/selftracked/internal/dump"
	"github.com/Spoloborota/selftracked/internal/load"
	"github.com/Spoloborota/selftracked/internal/migrate"
	"github.com/Spoloborota/selftracked/internal/scaffold"
	"github.com/Spoloborota/selftracked/internal/verb"
	"github.com/Spoloborota/selftracked/internal/verify"
)

func main() {
	os.Exit(run())
}

// run exists so the testscript harness can execute the real entrypoint
// in-process; os.Exit lives one frame up.
func run() int {
	// §8.6: the version gate the dispatcher runs before every verb. Wired
	// here because the gate's machinery (migrate → load) sits above cli
	// in the import graph.
	cli.VersionGate = migrate.CLIGate

	reg := &cli.Registry{}
	for _, v := range catalog() {
		if err := reg.Register(v); err != nil {
			// A registration failure is a build defect, not a runtime
			// condition: infrastructure exit, like any unclassified error.
			fmt.Fprintln(os.Stderr, err)
			const exitInfra = 2
			return exitInfra
		}
	}
	env := &cli.Env{Stdout: os.Stdout, Stderr: os.Stderr}
	return cli.Run(reg, env, os.Args[1:])
}

// catalog is the verb set the binary installs, extracted from run so a test
// can drive the SHIPPED composition — `load`'s converter above all — instead
// of restating it and proving nothing about this file.
func catalog() []cli.Verb {
	// The catalog's verbs register here as their stages build them; a verb
	// absent from this list does not exist — which is the §1 contract, not
	// a gap: an agent never gets a verb that does not fully work.
	base := []cli.Verb{dump.Verb(), load.Verb(verb.ConvertSkipMarker), verify.Verb(), scaffold.Verb()}
	all := make([]cli.Verb, 0, len(base)+len(verb.Verbs()))
	all = append(all, base...)
	all = append(all, verb.Verbs()...)

	return all
}
