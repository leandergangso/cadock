package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

func newLifecycleCommand(app *App, name string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name + " <service|--all>",
		Short: name + " a service",
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := loadEngine(app)
			plan := eng.SimpleCommandPlan(name, name+" is scaffolded")
			return runPlan(context.Background(), app, plan)
		},
	}

	cmd.Flags().Bool("all", false, "apply to all services")
	cmd.Flags().String("host", "", "one SSH host")
	cmd.Flags().String("group", "", "one server group")
	cmd.Flags().Bool("volumes", false, "remove volumes when supported")

	return cmd
}
