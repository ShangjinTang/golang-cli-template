package namespace

import (
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdNamespace(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{Use: "namespace", Short: "Inspect namespace resolution"}
	cmd.AddCommand(NewCmdShow(f))
	return cmd
}
