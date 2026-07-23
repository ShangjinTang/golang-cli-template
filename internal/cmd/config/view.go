package config

import (
	"context"
	"fmt"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/spf13/cobra"
)

type ViewOptions struct{ Factory *cmdutil.Factory }

func NewCmdView(f *cmdutil.Factory) *cobra.Command {
	opts := &ViewOptions{Factory: f}
	return &cobra.Command{Use: "view", Short: "Display the loaded configuration", Args: cmdutil.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return opts.Run(cmd.Context()) }}
}
func (o *ViewOptions) Run(context.Context) error {
	if o.Factory == nil || o.Factory.Config == nil {
		return fmt.Errorf("config command is not configured")
	}
	cfg, err := o.Factory.Config()
	if err != nil {
		return err
	}
	file := cfg.File()
	_, err = fmt.Fprintf(o.Factory.IOStreams.Out, "path: %s\nempty: %t\nversion: %d\ncurrent-context: %s\ncontexts: %d\n", cfg.Path(), cfg.IsEmpty(), file.Version, file.CurrentContext, len(file.Contexts))
	return err
}
