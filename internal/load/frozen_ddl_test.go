package load

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// TestFrozenDDLDigests pins the sha256 of the three frozen DDL texts, hashing
// the embedded ddlV1, ddlV2 and ddlV3 the loader byte-compares an old dump's
// DDL block against (§8.5). A frozen DDL is the text every dump of that schema
// version in the field was written against, so it changes with no commit.
// The byte comparisons alone cannot hold it: the corpora that restate it live
// in the same tree, so one change could edit both and keep every comparison
// green while every such dump stopped loading. A deliberate change needs a
// new schema version, not a new digest.
func TestFrozenDDLDigests(t *testing.T) {
	t.Parallel()

	for _, frozen := range []struct {
		file string
		text string
		want string
	}{
		{"internal/load/ddl_v1.sql", ddlV1, "2f292df0675264c9f64e59a36e02ba485cbda55739911df0eab0b7a70552779b"},
		{"internal/load/ddl_v2.sql", ddlV2, "7b6f6b2e7ba1ec55fa9a01a4a88e752fd2dc924c3341c94f383728f478668695"},
		{"internal/load/ddl_v3.sql", ddlV3, "5f9048de4e0d7db64df4cc654d11b5f665e10162df58c939fe2f94b25f307ccc"},
	} {
		sum := sha256.Sum256([]byte(frozen.text))
		got := hex.EncodeToString(sum[:])
		if got != frozen.want {
			t.Errorf("the frozen DDL %s changed: sha256 %s, pinned %s.\n"+
				"Every dump of its schema version in the field was written against these bytes, so the edit "+
				"makes them unloadable. A frozen DDL is never edited; a schema change takes a new version.",
				frozen.file, got, frozen.want)
		}
	}
}
