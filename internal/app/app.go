// Package app owns process-level CLI execution.
package app

import (
	"fmt"

	"github.com/ShangjinTang/golang-cli-template/internal/cmd/root"
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/ShangjinTang/golang-cli-template/internal/version"
)

// Main runs the application with process defaults and returns its exit code.
func Main() int {
	streams := iostreams.System()
	factory := &cmdutil.Factory{
		IOStreams: streams,
		Version:   version.Current(),
	}

	if err := root.NewCmdRoot(factory).Execute(); err != nil {
		fmt.Fprintf(streams.ErrOut, "error: %s\n", err)
		return 1
	}
	return 0
}
