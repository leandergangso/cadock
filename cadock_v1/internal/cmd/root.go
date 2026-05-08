package cmd

import (
	"github.com/spf13/cobra"
)

// App contains global CLI flag values.
type App struct {
	File    string
	Verbose bool
	NoColor bool
	Yes     bool
}

// NewRootCommand creates the Cadock root command.
func NewRootCommand() *cobra.Command {
	app := &App{}

	root := &cobra.Command{
		Use:   "cadock",
		Short: "Caddy-native Docker deployments for VPS servers",
	}

	root.PersistentFlags().StringVarP(&app.File, "file", "f", "deploy.yaml", "deploy file")
	root.PersistentFlags().BoolVarP(&app.Verbose, "verbose", "v", false, "show verbose command output")
	root.PersistentFlags().BoolVar(&app.NoColor, "no-color", false, "disable colored output")
	root.PersistentFlags().BoolVarP(&app.Yes, "yes", "y", false, "skip confirmations where supported")

	root.AddCommand(newInitCommand(app))
	root.AddCommand(newBootstrapCommand(app))
	root.AddCommand(newDeployCommand(app))
	root.AddCommand(newRollbackCommand(app))
	root.AddCommand(newStatusCommand(app))
	root.AddCommand(newLogsCommand(app))
	root.AddCommand(newLifecycleCommand(app, "restart"))
	root.AddCommand(newLifecycleCommand(app, "start"))
	root.AddCommand(newLifecycleCommand(app, "stop"))
	root.AddCommand(newLifecycleCommand(app, "remove"))
	root.AddCommand(newAccessoryCommand(app))
	root.AddCommand(newConfigCommand(app))
	root.AddCommand(newCaddyCommand(app))
	root.AddCommand(newDockerCommand(app))
	root.AddCommand(newDoctorCommand(app))

	return root
}
