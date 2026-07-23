// Package iostreams owns the process streams used by commands.
package iostreams

import (
	"io"
	"os"
)

// IOStreams contains the input and output streams for one command execution.
// Phase 2 adds terminal capability detection to this type.
type IOStreams struct {
	In     io.Reader
	Out    io.Writer
	ErrOut io.Writer
}

// System returns streams connected to the current process.
func System() *IOStreams {
	return &IOStreams{
		In:     os.Stdin,
		Out:    os.Stdout,
		ErrOut: os.Stderr,
	}
}
