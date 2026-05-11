package cmd

import (
	"github.com/leandergangso/cadock/internal/workflow"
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
			return workflow.BootstrapDeploy(cmd.Context(), global.ConfigPath, flags.Host, flags.Group, flags.Caddy)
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
			return workflow.BootstrapVPS(cmd.Context(), global.ConfigPath)
		},
	}

	cmd.Flags().StringVar(&flags.Destination, "destination", "", "ssh destination, e.g. user@host")
	cmd.MarkFlagRequired("destination")

	cmd.Flags().BoolVar(&flags.Firewall, "firewall", true, "setup firewall with ufw")
	cmd.Flags().BoolVar(&flags.Update, "update", true, "update system")
	cmd.Flags().BoolVar(&flags.SSHD, "sshd", true, "configure ssh & sshd")

	return cmd
}
