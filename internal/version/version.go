// Package version exposes build metadata injected with linker flags.
package version

// Name is the human-readable application name used in user-facing output.
// It is the single source of truth; commands reference it via Info instead of
// embedding the name as a string literal.
var Name = "golang-cli-template"

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info is the immutable build metadata used by a single command execution.
type Info struct {
	Name    string
	Version string
	Commit  string
	Date    string
}

// Current returns the build metadata configured for this binary.
func Current() Info {
	return Info{Name: Name, Version: Version, Commit: Commit, Date: Date}
}
