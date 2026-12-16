// Package version holds the CLI's own version string, set at build time.
package version

import "runtime/debug"

// version is overridden at build time via:
//
//	go build -ldflags "-X github.com/MALTOisHERE/blink-cli/internal/version.version=1.2.3"
//
// GoReleaser sets this automatically from the git tag on every release.
// It stays "dev" for a plain `go build`/`go run` from a local checkout.
var version = "dev"

// String returns the CLI's version: the ldflags-set value above when
// present, otherwise the module version Go itself records in the binary's
// build info for `go install .../blink@v1.2.3` - without this fallback,
// that install path would always report "dev" since it never runs
// GoReleaser's ldflags.
func String() string {
	if version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return version
}
