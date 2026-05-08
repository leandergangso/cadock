package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newBootstrapCommand(global *GlobalFlags) *cobra.Command {
	flags := &engine.BootstrapFlags{}

	command := &cobra.Command{
		Use:   "bootstrap",
		Short: "Prepare VPS hosts for Cadock deployments",
		RunE: func(cmd *cobra.Command, args []string) error {
			flags.File = global.File
			eng := engine.New(newReporter(global))
			return eng.Bootstrap(cmd.Context(), *flags)
		},
	}

	command.Flags().StringVar(&flags.Host, "host", "", "only bootstrap a specific SSH host")
	command.Flags().StringVar(&flags.Group, "group", "", "only bootstrap a specific server group")
	command.Flags().StringVar(&flags.Caddy, "caddy", "auto", "install Caddy: auto, true, or false")

	return command
}
