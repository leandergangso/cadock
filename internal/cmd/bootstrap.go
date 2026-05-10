package cmd

import (
	"github.com/leandergangso/cadock/internal/engine"
	"github.com/spf13/cobra"
)

func newBootstrapCmd(global *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Prepare hosts for Cadock deployments",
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
		Short: "Prepare existing hosts for Cadock deployments",
		RunE: func(cmd *cobra.Command, args []string) error {
			reporter := newPlanReporter(cmd, global)
			return engine.BootstrapDeploy(cmd.Context(), global.ConfigFile, flags.Host, flags.Group, flags.Caddy, reporter)
		},
	}

	//cmd.Flags().StringVar(&flags.Host, "host", "", "limit to one SSH host")
	//cmd.Flags().StringVar(&flags.Group, "group", "", "limit to one server group")
	//cmd.Flags().StringVar(&flags.Caddy, "caddy", "auto", "install Caddy: auto, true, or false")

	return cmd
}

func newBootstrapHardenCmd(global *globalFlags) *cobra.Command {
	var flags struct {
		Destination string
		//optional
		Firewall bool
		Update   bool
		SSHD     bool
	}

	cmd := &cobra.Command{
		Use:   "vps",
		Short: "Prepare a clean VPS for production use",
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO:
			reporter := newPlanReporter(cmd, global)
			return engine.BootstrapVPS(cmd.Context(), global.ConfigFile, reporter)
		},
	}

	cmd.Flags().StringVar(&flags.Destination, "destination", "", "ssh destination, e.g. user@host")
	cmd.MarkFlagRequired("destination")

	cmd.Flags().BoolVar(&flags.Firewall, "firewall", true, "setup firewall with ufw")
	cmd.Flags().BoolVar(&flags.Update, "update", true, "update system")
	cmd.Flags().BoolVar(&flags.SSHD, "sshd", true, "configure ssh & sshd")

	return cmd
}
