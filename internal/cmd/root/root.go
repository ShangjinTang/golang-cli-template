// Package root constructs the CLI command tree.
package root

import (
	"fmt"

	"github.com/ShangjinTang/golang-cli-template/internal/cmd/config"
	"github.com/ShangjinTang/golang-cli-template/internal/cmd/namespace"
	"github.com/ShangjinTang/golang-cli-template/internal/cmd/version"
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"github.com/ShangjinTang/golang-cli-template/internal/observability"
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
	cmd.PersistentFlags().BoolVar(&f.GlobalOptions.NoPrompt, "no-prompt", false, "disable interactive prompts")
	cmd.PersistentFlags().StringVar(&f.GlobalOptions.LogLevel, "log-level", "", "set log level: debug, info, warn, or error")
	cmd.PersistentFlags().StringVar(&f.GlobalOptions.Config, "config", "", "path to configuration file")
	cmd.PersistentFlags().StringVar(&f.GlobalOptions.Context, "context", "", "configuration context")
	cmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		return finalize(f, cmd)
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return cmdutil.NewUsageError(err)
	})
	cmd.AddCommand(version.NewCmdVersion(f))
	cmd.AddCommand(config.NewCmdConfig(f))
	cmd.AddCommand(namespace.NewCmdNamespace(f))
	return cmd
}

func finalize(f *cmdutil.Factory, cmd *cobra.Command) error {
	if f == nil || f.Interaction == nil || f.IOStreams == nil || f.GlobalOptions == nil || f.LookupEnv == nil {
		return fmt.Errorf("root command is not configured")
	}
	noPrompt, _, err := interaction.ParseBoolEnv(f.LookupEnv, "GOLANG_CLI_TEMPLATE_NO_PROMPT")
	if err != nil {
		return cmdutil.NewUsageError(err)
	}
	forceTTY, _, err := interaction.ParseBoolEnv(f.LookupEnv, "GOLANG_CLI_TEMPLATE_FORCE_TTY")
	if err != nil {
		return cmdutil.NewUsageError(err)
	}
	f.Interaction.NoPromptFromFlag = f.GlobalOptions.NoPrompt
	f.Interaction.NoPromptFromEnv = noPrompt
	f.IOStreams.ForceTerminalOutput = forceTTY
	levelValue := f.GlobalOptions.LogLevel
	if !cmd.Flags().Changed("log-level") {
		levelValue, _ = f.LookupEnv("GOLANG_CLI_TEMPLATE_LOG_LEVEL")
	}
	level, err := observability.ParseLevel(levelValue)
	if err != nil {
		return cmdutil.NewUsageError(err)
	}
	if f.Logger == nil || f.SetLogLevel == nil {
		return fmt.Errorf("root command logger is not configured")
	}
	f.SetLogLevel(level)
	f.GlobalOptions.ConfigFlagSet = cmd.Flags().Changed("config")
	f.GlobalOptions.ContextFlagSet = cmd.Flags().Changed("context")
	if f.GlobalOptions.ConfigFlagSet && f.GlobalOptions.Config == "" {
		return cmdutil.NewUsageError(fmt.Errorf("--config cannot be empty"))
	}
	if f.GlobalOptions.ContextFlagSet && f.GlobalOptions.Context == "" {
		return cmdutil.NewUsageError(fmt.Errorf("--context cannot be empty"))
	}
	return nil
}
