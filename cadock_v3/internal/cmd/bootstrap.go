package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

// BootstrapFlags contains flags for the bootstrap command.
type BootstrapFlags struct {
	Host  string
	Group string
	Caddy string
}

// newBootstrapCmd creates the VPS bootstrap command.
func newBootstrapCmd(global *GlobalFlags) *cobra.Command {
	flags := &BootstrapFlags{Caddy: "auto"}

	command := &cobra.Command{
		Use:   "bootstrap",
		Short: "Prepare VPS hosts for Cadock deployments",
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := ui.NewPlanReporter(
				ui.WithOutput(cmd.OutOrStdout()),
				ui.WithErrorOutput(cmd.ErrOrStderr()),
				ui.WithVerbose(global.Verbose),
				ui.WithNoColor(global.NoColor),
			)

			return engine.Bootstrap(cmd.Context(), global.File, flags.Host, flags.Group, flags.Caddy, reporter)
		},
	}

	command.Flags().StringVar(&flags.Host, "host", "", "limit to one SSH host")
	command.Flags().StringVar(&flags.Group, "group", "", "limit to one server group")
	command.Flags().StringVar(&flags.Caddy, "caddy", flags.Caddy, "install Caddy: auto, true, or false")

	return command
}
