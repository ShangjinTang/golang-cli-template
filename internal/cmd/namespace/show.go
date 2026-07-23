package namespace

import (
	"context"
	"fmt"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/spf13/cobra"
)

type ShowOptions struct {
	Factory    *cmdutil.Factory
	Namespace  string
	ShowSource bool
}

func NewCmdShow(f *cmdutil.Factory) *cobra.Command {
	opts := &ShowOptions{Factory: f}
	cmd := &cobra.Command{Use: "show", Short: "Show the resolved namespace", Args: cmdutil.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return opts.Run(cmd.Context(), cmd) }}
	cmd.Flags().StringVar(&opts.Namespace, "namespace", "", "namespace to use")
	cmd.Flags().BoolVar(&opts.ShowSource, "show-source", false, "show the namespace source")
	return cmd
}
func (o *ShowOptions) Run(_ context.Context, cmd *cobra.Command) error {
	if o.Factory == nil || o.Factory.Config == nil {
		return fmt.Errorf("namespace command is not configured")
	}
	cfg, err := o.Factory.Config()
	if err != nil {
		return err
	}
	contextEnv, contextEnvSet := o.Factory.LookupEnv("GOLANG_CLI_TEMPLATE_CONTEXT")
	selected, err := cmdutil.SelectContext(cfg, cmdutil.OptionalString{Value: o.Factory.GlobalOptions.Context, Set: o.Factory.GlobalOptions.ContextFlagSet}, cmdutil.OptionalString{Value: contextEnv, Set: contextEnvSet})
	if err != nil {
		return cmdutil.NewUsageError(err)
	}
	namespaceEnv, namespaceEnvSet := o.Factory.LookupEnv("GOLANG_CLI_TEMPLATE_NAMESPACE")
	var contextValue cmdutil.OptionalString
	if selected.Set && selected.Values.Namespace != nil {
		contextValue = cmdutil.OptionalString{Value: *selected.Values.Namespace, Set: true}
	}
	defaults := cfg.Defaults()
	var defaultValue cmdutil.OptionalString
	if defaults.Namespace != nil {
		defaultValue = cmdutil.OptionalString{Value: *defaults.Namespace, Set: true}
	}
	value := cmdutil.ResolveString(cmdutil.StringCandidates{Flag: cmdutil.OptionalString{Value: o.Namespace, Set: cmd.Flags().Changed("namespace")}, Environment: cmdutil.OptionalString{Value: namespaceEnv, Set: namespaceEnvSet}, Context: contextValue, ConfigDefault: defaultValue, Builtin: "default"})
	if !o.ShowSource {
		_, err := fmt.Fprintln(o.Factory.IOStreams.Out, value.Value)
		return err
	}
	if selected.Set {
		_, err = fmt.Fprintf(o.Factory.IOStreams.Out, "namespace: %s\nsource: %s\ncontext: %s\n", value.Value, value.Source, selected.Name)
	} else {
		_, err = fmt.Fprintf(o.Factory.IOStreams.Out, "namespace: %s\nsource: %s\n", value.Value, value.Source)
	}
	return err
}
