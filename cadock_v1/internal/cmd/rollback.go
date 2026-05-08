package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

func newRollbackCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rollback [service]",
		Short: "Roll back to a retained previous container",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := loadEngine(app)
			plan := eng.SimpleCommandPlan("Rollback", "rollback is scaffolded")
			return runPlan(context.Background(), app, plan)
		},
	}

	cmd.Flags().String("host", "", "one SSH host")
	cmd.Flags().String("group", "", "one server group")

	return cmd
}
