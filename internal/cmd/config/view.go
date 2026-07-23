package config

import (
	"context"
	"fmt"
	"strconv"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/config"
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
	out := o.Factory.IOStreams.Out
	if _, err := fmt.Fprintf(out, "path: %s\nempty: %t\nversion: %d\ncurrent-context: %s\ndefaults:\n", cfg.Path(), cfg.IsEmpty(), file.Version, displayString(file.CurrentContext)); err != nil {
		return err
	}
	if err := writeValues(out, "  ", cfg.Defaults()); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, "contexts:"); err != nil {
		return err
	}
	for _, name := range cfg.ContextNames() {
		if _, err := fmt.Fprintf(out, "  - name: %s\n", displayString(name)); err != nil {
			return err
		}
		values, _ := cfg.Context(name)
		if err := writeValues(out, "    ", values); err != nil {
			return err
		}
	}
	return nil
}

func writeValues(out interface{ Write([]byte) (int, error) }, prefix string, values config.Values) error {
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"endpoint", values.Endpoint},
		{"user", values.User},
		{"namespace", values.Namespace},
	} {
		if _, err := fmt.Fprintf(out, "%s%s: %s\n", prefix, field.name, displayValue(field.name, field.value)); err != nil {
			return err
		}
	}
	return nil
}

// displayValue is the single output boundary for configuration values. Add
// sensitive field names here before they are exposed by this command.
func displayValue(field string, value *string) string {
	switch field {
	case "token", "password":
		return "<redacted>"
	}
	if value == nil {
		return "<unset>"
	}
	return displayString(*value)
}

func displayString(value string) string { return strconv.Quote(value) }
