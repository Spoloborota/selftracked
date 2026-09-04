package verify

import "io"

// EmitJSONForTest exposes the verb's --json rendering to this package's
// external tests. The document's shape is a contract (§7: the `--json`
// document gains `"install"` beside `"fast"` and an `"ok"` array), and a test
// that re-implemented the rendering would be asserting its own copy.
func EmitJSONForTest(w io.Writer, rep Report) { emitJSON(w, rep) }
