// Package version exposes build metadata injected with linker flags.
package version

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info is the immutable build metadata used by a single command execution.
type Info struct {
	Version string
	Commit  string
	Date    string
}

// Current returns the build metadata configured for this binary.
func Current() Info {
	return Info{Version: Version, Commit: Commit, Date: Date}
}
