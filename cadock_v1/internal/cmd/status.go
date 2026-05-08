package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

func newStatusCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status [service]",
		Short: "Show service status",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := loadEngine(app)
			plan := eng.SimpleCommandPlan("Status", "status is scaffolded")
			return runPlan(context.Background(), app, plan)
		},
	}

	return cmd
}
