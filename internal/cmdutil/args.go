package cmdutil

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NoArgs rejects all positional arguments.
func NoArgs(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return NewUsageError(fmt.Errorf("accepts no arguments, received %d", len(args)))
}

// ExactArgs requires exactly n positional arguments.
func ExactArgs(n int) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) == n {
			return nil
		}
		return NewUsageError(fmt.Errorf("requires exactly %d argument(s), received %d", n, len(args)))
	}
}

// MinimumArgs requires at least n positional arguments.
func MinimumArgs(n int) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) >= n {
			return nil
		}
		return NewUsageError(fmt.Errorf("requires at least %d argument(s), received %d", n, len(args)))
	}
}
