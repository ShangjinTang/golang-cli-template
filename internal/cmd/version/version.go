// Package version implements the version command.
package version

import (
	"context"
	"fmt"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/spf13/cobra"
)

// Options contains dependencies for the version command.
type Options struct {
	Factory *cmdutil.Factory
}

// NewCmdVersion returns the version leaf command.
func NewCmdVersion(f *cmdutil.Factory) *cobra.Command {
	opts := &Options{Factory: f}
	return &cobra.Command{
		Use:   "version",
		Short: "Print build version information",
		Args:  cmdutil.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return opts.Run(cmd.Context())
		},
	}
}

// Run writes stable build metadata to stdout.
func (o *Options) Run(_ context.Context) error {
	if o.Factory == nil || o.Factory.IOStreams == nil {
		return fmt.Errorf("version command is not configured")
	}

	info := o.Factory.Version
	_, err := fmt.Fprintf(
		o.Factory.IOStreams.Out,
		"golang-cli-template %s\ncommit: %s\nbuilt: %s\n",
		info.Version,
		info.Commit,
		info.Date,
	)
	return err
}
