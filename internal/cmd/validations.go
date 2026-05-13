package cmd

import (
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			ui.Warn(cmd, "accepts %d arg(s), received %d", n, len(args))
			return cmd.Usage()
		}
		return nil
	}
}

func maximumNArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > n {
			ui.Warn(cmd, "accepts at most %d arg(s), received %d", n, len(args))
			return cmd.Usage()
		}
		return nil
	}
}
