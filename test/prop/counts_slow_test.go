//go:build slow

package prop_test

// The `slow` budget: rapid's own defaults, run as `go test -tags=slow
// ./test/prop`. Nothing in `make gates` selects this tag; it is the deeper
// sweep a stage close or a nightly runs when it can afford the minutes.
const (
	propChecks = 100
	propSteps  = 30
)
