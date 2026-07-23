// Package cmdutil contains dependencies shared by command constructors.
package cmdutil

import (
	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/ShangjinTang/golang-cli-template/internal/version"
)

// Factory holds dependencies for one root-command execution.
// It must not be reused for another Execute call.
type Factory struct {
	IOStreams     *iostreams.IOStreams
	Interaction   *interaction.Interaction
	GlobalOptions *GlobalOptions
	LookupEnv     func(string) (string, bool)
	Version       version.Info
}
