// Package version carries the build identity of the strk binary.
package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// dev is the version of a build made from a working tree.
const dev = "0.0.0-dev"

// Version is the semantic version stamped at release time with -ldflags;
// the default marks a build that was not stamped. Read it through Current.
var Version = dev

// releaseShaped is the version gate's release class with the leading `v` a
// module version carries: vX.Y.Z or vX.Y.Z-rc.N. A pseudo-version, a
// `+dirty` build and `(devel)` do not match.
var releaseShaped = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$`)

// Current is the version this binary reports: the stamped one when -ldflags
// set it, else the module version a `go install ...@vX.Y.Z` build embeds
// when that is a clean release, else 0.0.0-dev.
func Current() string {
	if Version != dev {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return dev
	}
	return resolve(info.Main.Version)
}

// resolve maps a module version to the reported one: a release-shaped
// version without its `v`, anything else to the development default. A
// build off a clean release tag therefore reports that release; any other
// working-tree build reports 0.0.0-dev.
func resolve(module string) string {
	if !releaseShaped.MatchString(module) {
		return dev
	}
	return strings.TrimPrefix(module, "v")
}

// String returns the version as it should appear in output.
func String() string { return "strk " + Current() }
