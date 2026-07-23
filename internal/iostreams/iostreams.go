// Package iostreams owns the process streams used by commands.
package iostreams

import (
	"bytes"
	"io"
	"os"

	"golang.org/x/term"
)

// IOStreams contains the input and output streams for one command execution.
// Phase 2 adds terminal capability detection to this type.
type IOStreams struct {
	In     io.Reader
	Out    io.Writer
	ErrOut io.Writer

	StdinIsTTY  func() bool
	StdoutIsTTY func() bool
	StderrIsTTY func() bool

	ForceTerminalOutput bool
	ColorDisabled       bool
}

// System returns streams connected to the current process.
func System() *IOStreams {
	return &IOStreams{
		In:     os.Stdin,
		Out:    os.Stdout,
		ErrOut: os.Stderr,
		StdinIsTTY: func() bool {
			return term.IsTerminal(int(os.Stdin.Fd()))
		},
		StdoutIsTTY: func() bool {
			return term.IsTerminal(int(os.Stdout.Fd()))
		},
		StderrIsTTY: func() bool {
			return term.IsTerminal(int(os.Stderr.Fd()))
		},
	}
}

// IsStdinTTY reports whether stdin is attached to a physical terminal.
func (s *IOStreams) IsStdinTTY() bool { return s != nil && s.StdinIsTTY != nil && s.StdinIsTTY() }

// IsStdoutTTY reports whether stdout is attached to a physical terminal.
func (s *IOStreams) IsStdoutTTY() bool { return s != nil && s.StdoutIsTTY != nil && s.StdoutIsTTY() }

// IsStderrTTY reports whether stderr is attached to a physical terminal.
func (s *IOStreams) IsStderrTTY() bool { return s != nil && s.StderrIsTTY != nil && s.StderrIsTTY() }

// IsTerminalOutput reports whether terminal-oriented output is enabled.
func (s *IOStreams) IsTerminalOutput() bool {
	return s != nil && (s.IsStdoutTTY() || s.ForceTerminalOutput)
}

// ColorEnabled reports whether commands may use terminal color.
func (s *IOStreams) ColorEnabled() bool {
	return s != nil && !s.ColorDisabled && s.IsTerminalOutput()
}

// TestStreams provides isolated streams that are non-TTY by default.
type TestStreams struct {
	IO     *IOStreams
	Stdout *bytes.Buffer
	Stderr *bytes.Buffer
}

// Test returns streams suitable for command tests.
func Test() TestStreams {
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	return TestStreams{
		IO: &IOStreams{
			In:          &bytes.Buffer{},
			Out:         stdout,
			ErrOut:      stderr,
			StdinIsTTY:  func() bool { return false },
			StdoutIsTTY: func() bool { return false },
			StderrIsTTY: func() bool { return false },
		},
		Stdout: stdout,
		Stderr: stderr,
	}
}
