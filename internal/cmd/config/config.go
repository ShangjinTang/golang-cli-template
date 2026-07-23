package config

import (
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdConfig(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "Inspect configuration"}
	cmd.AddCommand(NewCmdView(f))
	return cmd
}
