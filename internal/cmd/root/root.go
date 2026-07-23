// Package root constructs the CLI command tree.
package root

import (
	"github.com/ShangjinTang/golang-cli-template/internal/cmd/version"
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/spf13/cobra"
)

// NewCmdRoot creates a fresh root command for one execution.
func NewCmdRoot(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "golang-cli-template",
		Short:         "A maintainable Go CLI template",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	cmd.SetOut(f.IOStreams.Out)
	cmd.SetErr(f.IOStreams.ErrOut)
	cmd.AddCommand(version.NewCmdVersion(f))
	return cmd
}
