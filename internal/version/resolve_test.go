package version

import "testing"

// A module version reaches the output only when it is release-shaped: the
// `go install ...@vX.Y.Z` build, like a build off a clean release tag,
// reports X.Y.Z, and every other working-tree build keeps 0.0.0-dev.
func TestResolveTakesOnlyACleanRelease(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ module, want string }{
		{"v0.1.0", "0.1.0"},
		{"v1.22.333", "1.22.333"},
		{"v0.1.0-rc.1", "0.1.0-rc.1"},
		{"v0.0.0-20261010224552-564dcb9a0f9d", dev},
		{"v0.0.0-20261010224552-564dcb9a0f9d+dirty", dev},
		{"v0.1.0+dirty", dev},
		{"v0.1.0-beta.1", dev},
		{"0.1.0", dev},
		{"(devel)", dev},
		{"", dev},
	} {
		if got := resolve(c.module); got != c.want {
			t.Errorf("resolve(%q) = %q, want %q", c.module, got, c.want)
		}
	}
}
