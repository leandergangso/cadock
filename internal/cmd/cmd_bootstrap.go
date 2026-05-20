package cmd

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/spf13/cobra"
)

func newBootstrapCmd(*globalFlags) *cobra.Command {
	var flags struct {
		sshTarget string
		sshPort   int
	}

	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Bootstrap a server for Cadock",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if flags.sshTarget == "" {
				return fmt.Errorf("ssh target is required")
			}

			sshRunner := run.NewSSHTarget(flags.sshTarget, flags.sshPort, func(line string) {
				ui.Line("%s", line)
			})
			sshDocker := docker.New(sshRunner)
			sshCaddy := caddy.New(sshRunner)

			ui.Info("Bootstrapping server")
			ui.Line("  target: %s", flags.sshTarget)
			if flags.sshPort > 0 {
				ui.Line("  ssh port: %d", flags.sshPort)
			}
			ui.Line("")

			ui.Info("Ensuring Docker")
			if err := sshDocker.EnsureInstalled(cmd.Context()); err != nil {
				return err
			}

			ui.Info("Ensuring Caddy")
			if err := sshCaddy.EnsureInstalled(cmd.Context()); err != nil {
				return err
			}

			ui.Line("")
			ui.Success("Bootstrap complete")
			return nil
		},
	}

	cmd.Flags().StringVar(&flags.sshTarget, "ssh", "", "SSH target string like root@host or a host alias from ~/.ssh/config")
	cmd.Flags().IntVar(&flags.sshPort, "ssh-port", 0, "SSH port for the target host")

	return cmd
}
