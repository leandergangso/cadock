package cmd

import (
	"github.com/spf13/cobra"
)

// GlobalFlags contains flags shared by all commands.
// Keep this struct small; project-specific configuration belongs in deploy.yaml.
type GlobalFlags struct {
	File    string
	Verbose bool
	NoColor bool
	Yes     bool
}

// NewRootCommand creates the Cadock root command and registers subcommands.
func NewRootCommand() *cobra.Command {
	flags := &GlobalFlags{}

	root := &cobra.Command{
		Use:   "cadock",
		Short: "Caddy-native Docker deployments for VPSes",
		SilenceErrors: true,
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVarP(&flags.File, "file", "f", "deploy.yaml", "deploy file")
	root.PersistentFlags().BoolVarP(&flags.Verbose, "verbose", "v", false, "show detailed command output")
	root.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "disable colored output")
	root.PersistentFlags().BoolVarP(&flags.Yes, "yes", "y", false, "skip confirmations")

	root.AddCommand(newInitCommand(flags))
	root.AddCommand(newBootstrapCommand(flags))
	root.AddCommand(newDeployCommand(flags))
	root.AddCommand(newDemoCommand(flags))
	root.AddCommand(newConfigCommand(flags))

	return root
}
