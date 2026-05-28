package cmd

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/workflow"
	"github.com/spf13/cobra"
)

func newBootstrapCmd(*globalFlags) *cobra.Command {
	var flags struct {
		sshPort  int
		sshKey   string
		timezone string
		user     string
		harden   bool
		yes      bool
	}

	cmd := &cobra.Command{
		Use:     "bootstrap <ssh-target>",
		Aliases: []string{"harden"},
		Short:   "Bootstrap a VPS and optionally harden it",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("expected 1 argument, got %d", len(args))
			}
			return workflow.RunBootstrap(cmd.Context(), args[0], flags.sshPort, flags.timezone, flags.user, flags.sshKey, flags.harden, flags.yes)
		},
	}

	cmd.Flags().IntVar(&flags.sshPort, "ssh-port", 22, "SSH port for the target host")
	cmd.Flags().StringVar(&flags.sshKey, "ssh-key", "", "path to the SSH key pair used for user bootstrap")
	cmd.Flags().StringVar(&flags.timezone, "timezone", "UTC", "timezone to set on the server")
	cmd.Flags().StringVar(&flags.user, "user", "", "create and bootstrap an admin user with your local SSH key")
	cmd.Flags().BoolVar(&flags.harden, "harden", false, "apply SSH lockdown, firewall, and other hardening steps")
	cmd.Flags().BoolVar(&flags.yes, "yes", false, "skip the bootstrap confirmation prompt")

	return cmd
}
