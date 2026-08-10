//go:build !slow

package prop_test

// The default budget. rapid's own defaults are 100 checks of ~30 actions;
// this suite drives the REAL write pipeline per action (a transaction, a
// re-serialized dump, a re-rendered STATE.md, a sidecar) plus a `verify
// --fast` per action, so the shipped default is lowered to keep
// `go test ./...` — and `go test -race ./...`, which is several times
// slower — inside the budget a stage gate has. `make gates` runs this
// number; `-tags=slow` raises it (counts_slow_test.go), and
// `-rapid.checks` / `-rapid.steps` override either.
//
// -short divides the check count by five inside rapid itself.
const (
	propChecks = 30
	propSteps  = 25
)
