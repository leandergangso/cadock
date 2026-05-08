package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

func newCaddyCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "caddy", Short: "Inspect Caddy resources"}

	for _, name := range []string{"status", "routes", "reload", "remove"} {
		cmd.AddCommand(newDebugSubcommand(app, name, "caddy "+name))
	}

	return cmd
}

func newDockerCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "docker", Short: "Inspect Docker resources"}

	for _, name := range []string{"ps", "images", "cleanup"} {
		cmd.AddCommand(newDebugSubcommand(app, name, "docker "+name))
	}

	return cmd
}

func newDoctorCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check local and remote setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := loadEngine(app)
			plan := eng.SimpleCommandPlan("Doctor", "doctor checks are scaffolded")
			return runPlan(context.Background(), app, plan)
		},
	}

	cmd.Flags().String("host", "", "one SSH host")
	cmd.Flags().String("group", "", "one server group")
	cmd.Flags().Bool("local", false, "run local checks")
	cmd.Flags().Bool("remote", false, "run remote checks")
	cmd.Flags().Bool("json", false, "output JSON")

	return cmd
}

func newDebugSubcommand(app *App, use string, label string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: label,
		RunE: func(cmd *cobra.Command, args []string) error {
			eng := loadEngine(app)
			plan := eng.SimpleCommandPlan(label, label+" is scaffolded")
			return runPlan(context.Background(), app, plan)
		},
	}

	cmd.Flags().String("host", "", "one SSH host")
	cmd.Flags().String("group", "", "one server group")
	cmd.Flags().Bool("json", false, "output JSON")
	cmd.Flags().Bool("all", false, "show all where supported")
	cmd.Flags().Bool("containers", false, "include containers")
	cmd.Flags().Bool("images", false, "include images")
	cmd.Flags().Bool("volumes", false, "include volumes")

	return cmd
}
