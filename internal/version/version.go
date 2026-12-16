// Package version holds the CLI's own version string, set at build time.
package version

// Version is overridden at build time via:
//
//	go build -ldflags "-X github.com/MALTOisHERE/blink-cli/internal/version.Version=1.2.3"
//
// GoReleaser sets this automatically from the git tag on every release.
var Version = "dev"
