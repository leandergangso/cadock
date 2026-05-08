package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

func newAccessoryCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "accessory",
		Short: "Manage persistent support containers",
	}

	for _, name := range []string{"start", "stop", "restart", "status", "logs", "remove"} {
		cmd.AddCommand(newAccessorySubcommand(app, name))
	}

	return cmd
}

func newAccessorySubcommand(app *App, name string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name + " [name]",
		Short: name + " accessory",
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := loadEngine(app)
			plan := eng.SimpleCommandPlan("Accessory "+name, "accessory "+name+" is scaffolded")
			return runPlan(context.Background(), app, plan)
		},
	}

	cmd.Flags().String("host", "", "one SSH host")
	cmd.Flags().String("group", "", "one server group")
	cmd.Flags().Int("tail", 100, "number of log lines")
	cmd.Flags().BoolP("follow", "f", false, "follow logs")
	cmd.Flags().Bool("volumes", false, "remove volumes when supported")

	return cmd
}
