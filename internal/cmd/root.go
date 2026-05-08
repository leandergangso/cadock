package cmd

import (
	"github.com/spf13/cobra"
)

// GlobalFlags contains flags shared by all commands.
type GlobalFlags struct {
	File    string
	Verbose bool
	NoColor bool
	Yes     bool
}

// NewRootCmd creates the root Cadock command.
func NewRootCmd() *cobra.Command {
	flags := &GlobalFlags{}

	command := &cobra.Command{
		Use:           "cadock",
		Short:         "Caddy-native Docker deployments for VPS servers",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	command.PersistentFlags().StringVarP(&flags.File, "file", "f", "deploy.yaml", "deploy file")
	command.PersistentFlags().BoolVarP(&flags.Verbose, "verbose", "v", false, "stream command output")
	command.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "disable styled output")
	command.PersistentFlags().BoolVarP(&flags.Yes, "yes", "y", false, "skip confirmations where supported")

	command.AddCommand(newInitCmd(flags))
	command.AddCommand(newDeployCmd(flags))
	command.AddCommand(newBootstrapCmd(flags))
	command.AddCommand(newConfigCmd(flags))
	command.AddCommand(newDemoCmd(flags))

	return command
}
