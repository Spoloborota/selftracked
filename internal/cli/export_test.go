package cli

import "flag"

// FlagSetForTest exposes the registry's flag wiring so the structural
// --json test can enumerate what every registered sub actually carries.
func FlagSetForTest(v *Verb, s *Sub, jsonOut *bool) *flag.FlagSet {
	return flagSet(v.Name, s.Name, s, jsonOut)
}

// ClassifyForTest exposes the §6.1 mapper for direct assertion.
func ClassifyForTest(err error) (int, string) { return classify(err) }

// RootPageForTest exposes the root page renderer, so the help forms are held
// to the one string each must print.
func RootPageForTest(r *Registry) string { return rootPage(r) }

// SubPageForTest exposes the sub page renderer.
func SubPageForTest(v *Verb, s *Sub) string { return subPage(v, s) }

// IndexForTest exposes the subverb index renderer.
func IndexForTest(v *Verb) string { return subIndex(v) }

// PositionalsEndForTest resolves args against r the way §11.4's hook does
// once the dispatcher has handed it the registry.
func PositionalsEndForTest(r *Registry, args []string) (int, bool) {
	return (&Env{registry: r}).PositionalsEnd(args)
}

// GlossaryForTest exposes the glossary `strk help refs` prints.
func GlossaryForTest() string { return glossary }
