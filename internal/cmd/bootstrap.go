package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newBootstrapCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Prepare VPS hosts for Cadock deployments",
	}

	cmd.AddCommand(
		newBootstrapDeployCmd(global),
		newBootstrapHardenCmd(global),
	)

	return cmd
}

func newBootstrapDeployCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		Host  string
		Group string
		Caddy string
	}

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Prepare VPS hosts for Cadock deployments",
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := newPlanReporter(cmd, global)
			return engine.Bootstrap(cmd.Context(), global.ConfigFile, flags.Host, flags.Group, flags.Caddy, reporter)
		},
	}

	cmd.Flags().StringVar(&flags.Host, "host", "", "limit to one SSH host")
	cmd.Flags().StringVar(&flags.Group, "group", "", "limit to one server group")
	cmd.Flags().StringVar(&flags.Caddy, "caddy", "auto", "install Caddy: auto, true, or false")

	return cmd
}

func newBootstrapHardenCmd(*globalFlags) *cobra.Command {
	//var flags struct {
	//	TODO string
	//}

	cmd := &cobra.Command{
		Use:   "harden",
		Short: "Harden VPS hosts for Cadock deployments",
		RunE: func(cmd *cobra.Command, args []string) error {
			//reporter := newPlanReporter(cmd, global)
			//return engine.BootstrapHardenVPS(cmd.Context(), global.ConfigFile, flags.Host, flags.Group, flags.Caddy, reporter)
			return nil
		},
	}

	return cmd
}
