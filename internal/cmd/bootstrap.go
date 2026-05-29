package cmd

import (
	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newBootstrapCmd(*globalFlags) *cobra.Command {
	var flags struct {
		sshPort  int
		timezone string
		user     string
		harden   bool
	}

	cmd := &cobra.Command{
		Use:   "bootstrap <ssh-target>",
		Short: "Bootstrap a VPS and optionally harden it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return workflow.RunBootstrap(cmd.Context(), args[0], flags.sshPort, flags.timezone, flags.user, flags.harden)
		},
	}

	cmd.Flags().IntVar(&flags.sshPort, "ssh-port", 22, "SSH port for the target host")
	cmd.Flags().StringVar(&flags.timezone, "timezone", "UTC", "timezone to set on the server")
	cmd.Flags().StringVar(&flags.user, "user", "", "create and bootstrap an admin user using the selected public key")
	cmd.Flags().BoolVar(&flags.harden, "harden", false, "apply SSH lockdown and firewall")

	return cmd
}
