package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newDemoCommand(global *GlobalFlags) *cobra.Command {
	command := &cobra.Command{
		Use:   "demo",
		Short: "Run local demos for Cadock internals",
	}

	command.AddCommand(newDemoPlanCommand(global))

	return command
}

func newDemoPlanCommand(global *GlobalFlags) *cobra.Command {
	var flags engine.DemoPlanFlags

	command := &cobra.Command{
		Use:   "plan",
		Short: "Show the Cadock step logger and rollback/cleanup behavior",
		RunE: func(cmd *cobra.Command, args []string) error {
			e := engine.New(newReporter(global))
			return e.DemoPlan(cmd.Context(), flags)
		},
	}

	command.Flags().StringVar(&flags.FailAt, "fail-at", "", "step id to fail at")
	command.Flags().BoolVar(&flags.Warn, "warn", false, "emit a demo warning")

	return command
}
